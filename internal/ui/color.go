package ui

import (
	"fmt"
	"io"
	"os"
	"sync"

	"golang.org/x/term"
)

// ANSI SGR codes — kept minimal and readable on dark and light terminals.
const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	dim    = "\033[2m"
	cyan   = "\033[36m"
	green  = "\033[32m"
	yellow = "\033[33m"
	red    = "\033[31m"
	blue   = "\033[34m"
	magenta = "\033[35m"
	white  = "\033[37m"
	bright = "\033[97m"
)

var (
	colorOnce sync.Once
	colorOn   bool
)

// EnableColor forces color on/off. Empty string keeps auto-detect.
// Call early from main if needed; otherwise ColorEnabled() auto-detects.
func EnableColor(on bool) {
	colorOnce.Do(func() {})
	colorOn = on
}

// ColorEnabled reports whether ANSI colors should be used.
// Off when stdout is not a TTY, or when NO_COLOR is set (https://no-color.org/).
func ColorEnabled() bool {
	colorOnce.Do(func() {
		if _, ok := os.LookupEnv("NO_COLOR"); ok {
			colorOn = false
			return
		}
		if os.Getenv("TERM") == "dumb" {
			colorOn = false
			return
		}
		colorOn = term.IsTerminal(int(os.Stdout.Fd()))
	})
	return colorOn
}

// Wrap applies one or more SGR codes when color is enabled.
// Prefer a single Wrap(bold+cyan, s) over nesting Bold(Cyan(s)), which double-resets.
func Wrap(code, s string) string {
	if !ColorEnabled() || s == "" {
		return s
	}
	return code + s + reset
}

func Bold(s string) string     { return Wrap(bold, s) }
func Dim(s string) string      { return Wrap(dim, s) }
func Cyan(s string) string     { return Wrap(cyan, s) }
func Green(s string) string    { return Wrap(green, s) }
func Yellow(s string) string   { return Wrap(yellow, s) }
func Red(s string) string      { return Wrap(red, s) }
func Blue(s string) string     { return Wrap(blue, s) }
func Magenta(s string) string  { return Wrap(magenta, s) }
func Bright(s string) string   { return Wrap(bright, s) }
func BoldCyan(s string) string { return Wrap(bold+cyan, s) }
func BoldGreen(s string) string {
	return Wrap(bold+green, s)
}

// FprintRaw writes text for a raw-mode terminal: every \n becomes \r\n.
// Use this only while the terminal is in raw mode (e.g. entropy collection).
func FprintRaw(w io.Writer, a ...any) {
	s := fmt.Sprint(a...)
	// Ensure CR before each LF so the cursor returns to column 0.
	out := make([]byte, 0, len(s)+8)
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			if i == 0 || s[i-1] != '\r' {
				out = append(out, '\r')
			}
		}
		out = append(out, s[i])
	}
	_, _ = w.Write(out)
}

// FprintfRaw is fmt.Fprintf for raw-mode terminals.
func FprintfRaw(w io.Writer, format string, a ...any) {
	FprintRaw(w, fmt.Sprintf(format, a...))
}
