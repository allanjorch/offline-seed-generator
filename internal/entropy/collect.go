package entropy

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode"

	"offline-seed-generator/internal/ui"

	"golang.org/x/term"
)

// CollectConfig controls the interactive entropy collection phase.
type CollectConfig struct {
	// TargetBits overrides the pool target (0 = use pool's existing target).
	TargetBits float64
	// MinKeystrokes is a floor even if estimated bits somehow meet early (0 = no extra floor).
	MinKeystrokes int
	// AllowContinueAfterReady lets the user keep typing past the threshold (default true).
	AllowContinueAfterReady bool
	// Stdin/Stdout default to os.Stdin / os.Stdout.
	Stdin  *os.File
	Stdout io.Writer
	// OnProgress is called after each keystroke with a stats snapshot (optional).
	OnProgress func(Stats)
}

// CollectKeyboard runs a raw-terminal keystroke collection session until the pool is ready
// and the user presses Enter (or Esc to abort).
//
// Controls:
//   - Type freely: every keystroke (printable or not) contributes timing + content entropy
//   - Enter: finish early only if Ready(); otherwise ignored for completion (still counted)
//   - Esc or Ctrl-C: abort
//
// While collecting, Enter after Ready() finishes. Before Ready(), Enter is just another key
// (we still absorb the newline so the UI stays clean).
//
// Important: while the terminal is in raw mode, all output must use CR+LF (\r\n).
// Bare \n only moves down a line without returning to column 0.
func CollectKeyboard(pool *Pool, cfg CollectConfig) error {
	in := cfg.Stdin
	if in == nil {
		in = os.Stdin
	}
	out := cfg.Stdout
	if out == nil {
		out = os.Stdout
	}
	if cfg.MinKeystrokes <= 0 {
		cfg.MinKeystrokes = 32 // hard floor: never finish with a handful of keys
	}
	if cfg.TargetBits > 0 {
		pool.mu.Lock()
		pool.targetBits = cfg.TargetBits
		pool.mu.Unlock()
	}

	fd := int(in.Fd())
	if !term.IsTerminal(fd) {
		return collectFromPipe(pool, in, out, cfg)
	}

	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("entropy: raw mode: %w", err)
	}
	defer func() { _ = term.Restore(fd, oldState) }()

	// All UI below uses ui.FprintRaw / FprintfRaw so lines start at column 0.
	ui.FprintRaw(out, "\n")
	ui.FprintRaw(out, "  ", ui.BoldCyan("Entropy collection"), "\n")
	ui.FprintRaw(out, "  ", ui.Dim("─────────────────"), "\n")
	ui.FprintRaw(out, "  Type randomly on the keyboard. Timing and characters are mixed in.\n")
	ui.FprintRaw(out, "  ", ui.Yellow("Do not type secrets you care about (passwords, existing seeds)."), "\n")
	ui.FprintRaw(out, "  When the bar is full, press ", ui.Bold("Enter"), " to continue (or keep typing for more).\n")
	ui.FprintRaw(out, "  Press ", ui.Bold("Esc"), " to abort.\n")
	ui.FprintRaw(out, "\n")
	renderProgress(out, pool.Snapshot())

	buf := make([]byte, 1)
	for {
		n, err := in.Read(buf)
		if err != nil {
			return fmt.Errorf("entropy: read: %w", err)
		}
		if n == 0 {
			continue
		}
		b := buf[0]
		now := time.Now()

		// Esc
		if b == 0x1b {
			ui.FprintRaw(out, "\n\n  ", ui.Yellow("Aborted."), "\n")
			return fmt.Errorf("entropy: aborted by user")
		}
		// Ctrl-C
		if b == 0x03 {
			ui.FprintRaw(out, "\n\n  ", ui.Yellow("Interrupted."), "\n")
			return fmt.Errorf("entropy: interrupted")
		}

		// Enter / newline: finish if ready and min keystrokes met.
		if b == '\r' || b == '\n' {
			stats := pool.Snapshot()
			if stats.Ready && stats.Keystrokes >= cfg.MinKeystrokes {
				// Confirming Enter is a control action, not more "collection."
				// Leave the progress line as the user last saw it (no second bar,
				// no +1 on the key counter). Still fold in a final system mix.
				_ = pool.MixSystem(32)
				ui.FprintRaw(out, "\n  ", ui.Green("Threshold met."), " Mixing final system entropy…\n")
				return nil
			}
			// Not ready: count Enter as a keystroke and continue.
			pool.AddKeystroke(rune(b), now)
			if cfg.OnProgress != nil {
				cfg.OnProgress(pool.Snapshot())
			}
			renderProgress(out, pool.Snapshot())
			continue
		}

		// Record other bytes as entropy (including high bytes as raw values).
		pool.AddKeystroke(rune(b), now)

		// Occasional extra system mix so CSPRNG stays in the transcript.
		if pool.Keystrokes()%40 == 0 {
			_ = pool.MixSystem(16)
		}

		if cfg.OnProgress != nil {
			cfg.OnProgress(pool.Snapshot())
		}
		renderProgress(out, pool.Snapshot())
	}
}

// collectFromPipe supports non-interactive / scripted entropy feeding (for tests and --stdin-entropy).
// Reads all available data as key material with synthetic timing, then requires Ready().
func collectFromPipe(pool *Pool, in io.Reader, out io.Writer, cfg CollectConfig) error {
	fmt.Fprintln(out, "  "+ui.Dim("(non-tty: reading entropy from stdin)"))
	data, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return fmt.Errorf("entropy: stdin empty and not a terminal")
	}
	base := time.Now()
	for i, b := range data {
		// Synthetic spacing so interval path is exercised; real timing comes from tty path.
		pool.AddKeystroke(rune(b), base.Add(time.Duration(i)*time.Millisecond))
	}
	_ = pool.MixSystem(64)
	stats := pool.Snapshot()
	fmt.Fprintf(out, "  estimated ≈ %.0f / %.0f bits from %d bytes  keys:%d\n",
		stats.EstimatedBits, stats.TargetBits, len(data), stats.Keystrokes)
	if !stats.Ready || stats.Keystrokes < cfg.MinKeystrokes {
		return fmt.Errorf("entropy: insufficient input (estimated %.0f / %.0f bits, %d keystrokes)",
			stats.EstimatedBits, stats.TargetBits, stats.Keystrokes)
	}
	return nil
}

func renderProgress(out io.Writer, s Stats) {
	const width = 40
	pct := s.EstimatedBits / s.TargetBits
	if pct < 0 {
		pct = 0
	}
	filled := int(pct * width)
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	// Color the filled portion of the bar.
	var bar string
	if filled > 0 {
		fill := strings.Repeat("█", filled)
		empty := strings.Repeat("░", width-filled)
		if s.Ready {
			bar = ui.Green(fill) + ui.Dim(empty)
		} else {
			bar = ui.Cyan(fill) + ui.Dim(empty)
		}
	} else {
		bar = ui.Dim(strings.Repeat("░", width))
	}

	bits := fmt.Sprintf("%5.0f / %.0f bits", s.EstimatedBits, s.TargetBits)
	keys := fmt.Sprintf("keys:%d", s.Keystrokes)

	var status string
	if s.Ready {
		status = ui.BoldGreen("READY — press Enter to continue")
	} else {
		status = ui.Dim("keep typing…")
	}

	// Carriage return so the bar updates in place (raw mode: stay on one line).
	// Pad with spaces to clear any leftover longer status text.
	line := fmt.Sprintf("\r  [%s] %s  %s  %s   ", bar, bits, keys, status)
	// Clear to end of line so shrinking status does not leave garbage.
	line += "\033[K"
	fmt.Fprint(out, line)
}

// PromptLine reads a single line of text in cooked mode (for passphrase length, verification, etc.).
func PromptLine(prompt string) (string, error) {
	fmt.Fprint(os.Stdout, prompt)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// IsPrintable reports whether r is a visible character (for optional UI echo — we do not echo by default).
func IsPrintable(r rune) bool {
	return unicode.IsPrint(r) && r != ' '
}
