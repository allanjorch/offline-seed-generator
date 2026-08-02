// Package ui provides small terminal presentation helpers for the wizard and CLI.
package ui

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// Banner prints the program title block.
func Banner(w io.Writer) {
	fmt.Fprintln(w, "")
	top := "  ╔══════════════════════════════════════════════════════════╗"
	mid1 := "  ║     Offline Seed & Passphrase Generator                  ║"
	mid2 := "  ║     BIP-39 (24 words)  ·  EFF Diceware passphrase        ║"
	bot := "  ╚══════════════════════════════════════════════════════════╝"
	fmt.Fprintln(w, Cyan(top))
	fmt.Fprintln(w, BoldCyan(mid1))
	fmt.Fprintln(w, Cyan(mid2))
	fmt.Fprintln(w, Cyan(bot))
	fmt.Fprintln(w, "")
}

// Section prints a labeled section header.
func Section(w io.Writer, title string) {
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  %s %s\n", Cyan("▸"), BoldCyan(title))
	fmt.Fprintf(w, "  %s\n", Dim(strings.Repeat("─", utf8.RuneCountInString(title)+2)))
}

// Para prints a wrapped-ish paragraph with indent (simple fixed wrap at ~72 cols).
func Para(w io.Writer, text string) {
	const width = 70
	indent := "  "
	words := strings.Fields(text)
	if len(words) == 0 {
		return
	}
	line := indent + words[0]
	for _, word := range words[1:] {
		if utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) > width+utf8.RuneCountInString(indent) {
			fmt.Fprintln(w, line)
			line = indent + word
		} else {
			line += " " + word
		}
	}
	fmt.Fprintln(w, line)
}

// Warn prints a warning line.
func Warn(w io.Writer, text string) {
	fmt.Fprintf(w, "  %s  %s\n", Yellow("⚠"), Yellow(text))
}

// OK prints a success/info line.
func OK(w io.Writer, text string) {
	fmt.Fprintf(w, "  %s  %s\n", Green("✓"), text)
}

// displayWidth returns the number of terminal columns for s.
// Good enough for Latin text and punctuation (e.g. em-dash); not full East-Asian width.
func displayWidth(s string) int {
	return utf8.RuneCountInString(s)
}

// padRight pads s with spaces on the right to displayWidth n.
func padRight(s string, n int) string {
	w := displayWidth(s)
	if w >= n {
		return s
	}
	return s + strings.Repeat(" ", n-w)
}

// padCenter pads s with spaces on both sides to displayWidth n (extra space on the right if odd).
func padCenter(s string, n int) string {
	w := displayWidth(s)
	if w >= n {
		return s
	}
	left := (n - w) / 2
	right := n - w - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
}

// Box prints a framed block with a flush right border on every row.
// Title and body are measured by display width (runes), not bytes, so multi-byte
// characters like "—" do not steal padding or stagger the right │.
//
// body may contain newlines; empty body yields a title-only box.
func Box(w io.Writer, title, body string) {
	var lines []string
	if body != "" {
		// Preserve intentional blank lines but drop a single trailing empty from Split.
		lines = strings.Split(body, "\n")
	}
	boxLines(w, title, lines)
}

// BoxLines is Box with pre-split body lines (each line is one row inside the frame).
func BoxLines(w io.Writer, title string, lines []string) {
	boxLines(w, title, lines)
}

func boxLines(w io.Writer, title string, lines []string) {
	inner := boxInnerWidth(title, lines)

	// Frame: ┌─…─┐  with one space padding on each side of content → inner+2 ─ chars.
	hbar := strings.Repeat("─", inner+2)
	fmt.Fprintf(w, "  %s\n", Cyan("┌"+hbar+"┐"))

	if title != "" {
		fmt.Fprintf(w, "  %s %s %s\n", Cyan("│"), Bold(padRight(title, inner)), Cyan("│"))
		if len(lines) > 0 {
			fmt.Fprintf(w, "  %s\n", Cyan("├"+hbar+"┤"))
		}
	}
	for _, l := range lines {
		padded := padRight(l, inner)
		if strings.TrimSpace(l) != "" {
			padded = Bright(padded)
		}
		fmt.Fprintf(w, "  %s %s %s\n", Cyan("│"), padded, Cyan("│"))
	}
	fmt.Fprintf(w, "  %s\n", Cyan("└"+hbar+"┘"))
}

// MnemonicTitle is the standard BIP-39 box title.
const MnemonicTitle = "24-word BIP-39 mnemonic — write this down carefully"

// FormatMnemonicLines returns fixed-width two-column rows for a 24-word seed.
// Every line has the same display width so a surrounding box stays square.
func FormatMnemonicLines(mnemonic string) []string {
	parts := strings.Fields(mnemonic)
	lines := make([]string, 0, 12)
	for i := 0; i < 12; i++ {
		left := formatWordPlain(i+1, wordAt(parts, i))
		right := formatWordPlain(i+13, wordAt(parts, i+12))
		// "  " between columns; each side is exactly 16 runes → 34 total.
		lines = append(lines, left+"  "+right)
	}
	return lines
}

func wordAt(parts []string, idx int) string {
	if idx < 0 || idx >= len(parts) {
		return ""
	}
	return parts[idx]
}

// formatWordPlain: " 1. abandon     " — always 16 display columns (2+2+12).
func formatWordPlain(num int, word string) string {
	return fmt.Sprintf("%2d. %-12s", num, word)
}

// BoxMnemonic prints the 24-word seed inside a consistent box.
// The two-column list is treated as one fixed-width block and centered under
// the title, so every row shares the same left padding (columns stay aligned)
// and spare width is split left/right instead of sitting only on the right.
func BoxMnemonic(w io.Writer, mnemonic string) {
	lines := FormatMnemonicLines(mnemonic)
	inner := boxInnerWidth(MnemonicTitle, lines)
	centered := make([]string, len(lines))
	for i, l := range lines {
		centered[i] = padCenter(l, inner)
	}
	BoxLines(w, MnemonicTitle, centered)
}

// boxInnerWidth mirrors the width rule used by boxLines.
func boxInnerWidth(title string, lines []string) int {
	inner := 0
	if title != "" {
		inner = displayWidth(title)
	}
	for _, l := range lines {
		if dw := displayWidth(l); dw > inner {
			inner = dw
		}
	}
	if inner < 40 {
		inner = 40
	}
	return inner
}

// DefaultBodyWrap is the preferred inner width for long passphrase lines.
const DefaultBodyWrap = 56

// FormatPassphraseLines wraps a space-separated passphrase for boxing.
// Short phrases stay on one line; longer ones wrap on word boundaries.
func FormatPassphraseLines(passphrase string, wrapAt int) []string {
	if wrapAt <= 0 {
		wrapAt = DefaultBodyWrap
	}
	words := strings.Fields(passphrase)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	var cur string
	for _, word := range words {
		if cur == "" {
			cur = word
			continue
		}
		// +1 for the space
		if displayWidth(cur)+1+displayWidth(word) > wrapAt {
			lines = append(lines, cur)
			cur = word
		} else {
			cur += " " + word
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// BoxPassphrase prints a Diceware passphrase inside a box (wraps long phrases).
func BoxPassphrase(w io.Writer, title, passphrase string) {
	BoxLines(w, title, FormatPassphraseLines(passphrase, DefaultBodyWrap))
}

// NumberedMnemonic prints a 24-word seed in two columns (unboxed). Prefer BoxMnemonic.
func NumberedMnemonic(w io.Writer, mnemonic string) {
	for _, line := range FormatMnemonicLines(mnemonic) {
		fmt.Fprintf(w, "      %s\n", Bright(line))
	}
}

// Pause waits for Enter.
func Pause(w io.Writer, r io.Reader, msg string) {
	if msg == "" {
		msg = "Press Enter to continue…"
	}
	fmt.Fprintf(w, "\n  %s", Dim(msg))
	b := make([]byte, 64)
	_, _ = r.Read(b)
	fmt.Fprintln(w)
}
