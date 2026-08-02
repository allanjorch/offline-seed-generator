// Offline Seed & Passphrase Generator
//
// Fully self-contained static Go binary for air-gapped generation of:
//   - 24-word BIP-39 English mnemonics
//   - EFF Long Wordlist Diceware passphrases
//
// Primary entropy: user keyboard timing + keystrokes, mixed with crypto/rand.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"offline-seed-generator/internal/bip39"
	"offline-seed-generator/internal/diceware"
	"offline-seed-generator/internal/entropy"
	"offline-seed-generator/internal/ui"
	"offline-seed-generator/internal/wizard"
)

// version is set at link time via -X main.version=...
var version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("offline-seed-generator", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var (
		showVersion    = fs.Bool("version", false, "print version and exit")
		seedOnly       = fs.Bool("seed", false, "generate only a 24-word BIP-39 seed")
		passOnly       = fs.Bool("passphrase", false, "generate only a Diceware passphrase")
		passWords      = fs.Int("words", 0, "passphrase word count (default 7 in wizard; required intent with -passphrase)")
		targetBits     = fs.Float64("target-bits", entropy.DefaultTargetBits, "conservative user-entropy threshold before generation")
		skipVerify     = fs.Bool("skip-verify", false, "skip optional seed word verification in the wizard")
		nonInteractive = fs.Bool("non-interactive", false, "require stdin entropy bytes (no TTY wizard prompts beyond collection)")
		quiet          = fs.Bool("quiet", false, "minimal output (secrets only; still needs entropy collection)")
		verbose        = fs.Bool("verbose", false, "extra diagnostic info (no secrets beyond normal display)")
	)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, `offline-seed-generator %s — air-gapped BIP-39 seed & Diceware passphrase tool

Usage:
  offline-seed-generator                  Interactive wizard (default)
  offline-seed-generator -seed            24-word BIP-39 seed only
  offline-seed-generator -passphrase      Diceware passphrase only
  offline-seed-generator -seed -passphrase Both, without full wizard chrome

Flags:
`, version)
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, `
Entropy:
  Type on the keyboard until the progress bar is full, then press Enter.
  Estimated bits are conservative (timing + keystrokes). crypto/rand is always mixed.
  Non-TTY: pipe data to stdin (must still meet -target-bits with the same accounting).

Examples:
  offline-seed-generator
  offline-seed-generator -seed -target-bits 256
  offline-seed-generator -passphrase -words 8
  cat /path/to/random.bin | offline-seed-generator -seed -non-interactive -quiet
`)
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Println(version)
		return 0
	}

	// Default passphrase words when using CLI modes.
	pw := *passWords
	if pw == 0 {
		pw = diceware.DefaultWordCount
	}

	// Pure wizard when no mode flags.
	if !*seedOnly && !*passOnly {
		if *nonInteractive {
			fmt.Fprintln(os.Stderr, "error: wizard requires a TTY; use -seed and/or -passphrase with -non-interactive")
			return 2
		}
		_, err := wizard.Run(wizard.Config{
			TargetBits:      *targetBits,
			PassphraseWords: *passWords, // 0 = ask
			SkipVerify:      *skipVerify,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		return 0
	}

	// CLI / scriptable path.
	return runCLI(cliOpts{
		seed:       *seedOnly,
		pass:       *passOnly,
		passWords:  pw,
		targetBits: *targetBits,
		quiet:      *quiet,
		verbose:    *verbose,
	})
}

type cliOpts struct {
	seed, pass bool
	passWords  int
	targetBits float64
	quiet      bool
	verbose    bool
}

func runCLI(o cliOpts) int {
	out := io.Writer(os.Stdout)
	if !o.quiet {
		ui.Banner(out)
		ui.Para(out, "CLI mode: collect entropy, then generate the requested material.")
		if o.verbose {
			ui.Para(out, fmt.Sprintf("target-bits=%.0f  seed=%v  passphrase=%v words=%d",
				o.targetBits, o.seed, o.pass, o.passWords))
		}
	}

	pool, err := entropy.NewPool(o.targetBits)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	collectOut := out
	if o.quiet {
		collectOut = os.Stderr // keep progress off stdout so secrets stay clean for piping
	}
	if err := entropy.CollectKeyboard(pool, entropy.CollectConfig{
		TargetBits:    o.targetBits,
		MinKeystrokes: 32,
		Stdin:         os.Stdin,
		Stdout:        collectOut,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	if o.verbose {
		s := pool.Snapshot()
		fmt.Fprintf(os.Stderr, "entropy: estimated=%.1f target=%.1f keys=%d sys=%d\n",
			s.EstimatedBits, s.TargetBits, s.Keystrokes, s.SysBytes)
	}

	if o.seed {
		ent := make([]byte, bip39.EntropyBytes)
		if _, err := pool.Read(ent); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		mnemonic, err := bip39.MnemonicFromEntropy(ent)
		for i := range ent {
			ent[i] = 0
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		if o.quiet {
			fmt.Println(mnemonic)
		} else {
			ui.Section(out, "BIP-39 seed (24 words)")
			ui.BoxMnemonic(out, mnemonic)
			fmt.Fprintln(out)
		}
	}

	if o.pass {
		if o.passWords < diceware.MinWordCount || o.passWords > diceware.MaxWordCount {
			fmt.Fprintf(os.Stderr, "error: -words must be %d–%d\n", diceware.MinWordCount, diceware.MaxWordCount)
			return 2
		}
		pass, err := diceware.Generate(o.passWords, pool.Reader())
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		if o.quiet {
			fmt.Println(pass)
		} else {
			ui.Section(out, fmt.Sprintf("Diceware passphrase (%d words, ≈ %.0f bits)",
				o.passWords, diceware.EstimatedBits(o.passWords)))
			ui.BoxPassphrase(out, fmt.Sprintf("%d-word Diceware passphrase", o.passWords), pass)
			fmt.Fprintln(out)
		}
	}

	if !o.quiet {
		ui.Warn(out, "Write down carefully. Power off when finished. Stay offline.")
		fmt.Fprintln(out)
	}
	return 0
}
