// Package wizard implements the interactive default flow.
package wizard

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"offline-seed-generator/internal/bip39"
	"offline-seed-generator/internal/diceware"
	"offline-seed-generator/internal/entropy"
	"offline-seed-generator/internal/ui"
)

// Config controls wizard behavior.
type Config struct {
	TargetBits       float64
	PassphraseWords  int // 0 = ask user (default 7)
	SkipVerify       bool
	Stdout           io.Writer
	Stdin            *os.File
}

// Result holds generated material (caller should wipe when done if desired).
type Result struct {
	Mnemonic   string
	Passphrase string
	PassWords  int
}

// Run executes the full guided experience.
func Run(cfg Config) (*Result, error) {
	out := cfg.Stdout
	if out == nil {
		out = os.Stdout
	}
	in := cfg.Stdin
	if in == nil {
		in = os.Stdin
	}
	if cfg.TargetBits <= 0 {
		cfg.TargetBits = entropy.DefaultTargetBits
	}

	ui.Banner(out)
	welcome(out)

	// --- Entropy ---
	ui.Section(out, "Step 1 · Collect entropy")
	ui.Para(out, "This tool mixes your keyboard timing and keystrokes with the operating system's CSPRNG (via Go crypto/rand). Generation will not proceed until a conservative estimate of your contribution exceeds the target.")
	ui.Warn(out, "Keyboard entropy is imperfect. Prefer a clean live USB and power off when finished.")
	fmt.Fprintln(out)

	pool, err := entropy.NewPool(cfg.TargetBits)
	if err != nil {
		return nil, err
	}

	if err := entropy.CollectKeyboard(pool, entropy.CollectConfig{
		TargetBits:              cfg.TargetBits,
		MinKeystrokes:           32,
		AllowContinueAfterReady: true,
		Stdin:                   in,
		Stdout:                  out,
	}); err != nil {
		return nil, err
	}

	stats := pool.Snapshot()
	ui.OK(out, fmt.Sprintf("User-estimated entropy ≈ %.0f bits (%d keystrokes); system CSPRNG mixed in.",
		stats.EstimatedBits, stats.Keystrokes))

	// --- BIP-39 ---
	ui.Section(out, "Step 2 · BIP-39 seed phrase (24 words)")
	ui.Para(out, "Generating 256 bits of seed entropy plus BIP-39 checksum → 24 English words.")

	ent := make([]byte, bip39.EntropyBytes)
	if _, err := pool.Read(ent); err != nil {
		return nil, fmt.Errorf("seed entropy: %w", err)
	}
	mnemonic, err := bip39.MnemonicFromEntropy(ent)
	// Wipe raw entropy
	for i := range ent {
		ent[i] = 0
	}
	if err != nil {
		return nil, err
	}

	fmt.Fprintln(out)
	ui.BoxMnemonic(out, mnemonic)
	fmt.Fprintln(out)
	ui.Warn(out, "Anyone with this phrase can spend your funds. Never photograph or store it online.")

	// --- Passphrase length ---
	ui.Section(out, "Step 3 · Diceware passphrase (EFF Long Wordlist)")
	n := cfg.PassphraseWords
	if n == 0 {
		n, err = askPassphraseLength(out, in)
		if err != nil {
			return nil, err
		}
	} else if n < diceware.MinWordCount || n > diceware.MaxWordCount {
		// Pre-set via config/CLI — still reject out of range rather than looping a prompt.
		return nil, fmt.Errorf("passphrase length must be %d–%d", diceware.MinWordCount, diceware.MaxWordCount)
	}

	ui.Para(out, fmt.Sprintf("Generating a %d-word passphrase (≈ %.0f bits). Useful as a wallet passphrase, password manager master password, or disk encryption secret.",
		n, diceware.EstimatedBits(n)))

	pass, err := diceware.Generate(n, pool.Reader())
	if err != nil {
		return nil, err
	}

	fmt.Fprintln(out)
	ui.BoxPassphrase(out, fmt.Sprintf("%d-word Diceware passphrase", n), pass)
	fmt.Fprintln(out)

	// --- Optional verification ---
	if !cfg.SkipVerify {
		ui.Section(out, "Step 4 · Optional verification")
		ui.Para(out, "Confirm a few words from your seed so you know your notes are correct. Press Enter to skip.")
		if err := verifyMnemonic(out, in, mnemonic); err != nil {
			ui.Warn(out, err.Error())
			ui.Para(out, "Continuing without full verification. Double-check your written copy.")
		}
	}

	// --- Closing ---
	ui.Section(out, "Done")
	reminders(out)

	return &Result{
		Mnemonic:   mnemonic,
		Passphrase: pass,
		PassWords:  n,
	}, nil
}

func welcome(out io.Writer) {
	ui.Section(out, "Welcome")
	ui.Para(out, "You are about to generate a 24-word BIP-39 wallet seed and a Diceware passphrase in a self-contained offline tool.")
	ui.Para(out, "Threat model: this helps when you distrust a single black-box RNG (including some hardware wallets). You actively contribute entropy. It does not replace good physical dice or a well-audited TRNG, and it does not protect you if this machine is already compromised.")
	ui.Para(out, "Recommended: run from a clean live USB/ISO, stay offline, write results on paper, then power off.")
}

func askPassphraseLength(out io.Writer, in io.Reader) (int, error) {
	for {
		fmt.Fprintf(out, "  How many words? [%d–%d, default %d]: ",
			diceware.MinWordCount, diceware.MaxWordCount, diceware.DefaultWordCount)
		line, err := readLine(in)
		if err != nil {
			return 0, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			return diceware.DefaultWordCount, nil
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			fmt.Fprintf(out, "  %s\n", ui.Yellow(fmt.Sprintf("Please enter a number between %d and %d (or press Enter for %d).",
				diceware.MinWordCount, diceware.MaxWordCount, diceware.DefaultWordCount)))
			continue
		}
		if n < diceware.MinWordCount || n > diceware.MaxWordCount {
			fmt.Fprintf(out, "  %s\n", ui.Yellow(fmt.Sprintf("Out of range — choose %d–%d (or press Enter for %d).",
				diceware.MinWordCount, diceware.MaxWordCount, diceware.DefaultWordCount)))
			continue
		}
		return n, nil
	}
}

func verifyMnemonic(out io.Writer, in io.Reader, mnemonic string) error {
	parts := strings.Fields(mnemonic)
	// Ask for words 1, 12, and 24 (1-based).
	checks := []int{0, 11, 23}
	for _, idx := range checks {
		fmt.Fprintf(out, "  Word #%d: ", idx+1)
		line, err := readLine(in)
		if err != nil {
			return err
		}
		line = strings.TrimSpace(strings.ToLower(line))
		if line == "" {
			fmt.Fprintln(out, "  (skipped)")
			return nil
		}
		if line != parts[idx] {
			return fmt.Errorf("word #%d does not match — check your notes", idx+1)
		}
		ui.OK(out, fmt.Sprintf("word #%d OK", idx+1))
	}
	// Also re-validate BIP-39 checksum of the full phrase we generated.
	ok, err := bip39.ValidateChecksum(mnemonic)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("internal checksum failure — do not use this seed")
	}
	ui.OK(out, "verification complete; BIP-39 checksum valid")
	return nil
}

func reminders(out io.Writer) {
	ui.Para(out, "Write both secrets carefully. Prefer paper (or metal backup for the seed). Verify your copy before wiping the machine.")
	ui.Para(out, "Do not type these into a networked device for storage. Power off this machine when finished.")
	ui.Para(out, "If you used a live environment, discard the session; do not hibernate or leave the machine unattended with secrets on screen.")
	fmt.Fprintln(out)
	ui.OK(out, "Stay safe.")
	fmt.Fprintln(out)
}

func readLine(in io.Reader) (string, error) {
	// Cooked mode after CollectKeyboard restores the terminal.
	r := bufio.NewReader(in)
	line, err := r.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}
