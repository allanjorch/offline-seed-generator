package ui

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

var ansiRE = regexp.MustCompile(`\033\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiRE.ReplaceAllString(s, "")
}

// rightBorderCols returns the display column of the last non-space rune on each content line.
func rightBorderAligned(t *testing.T, rendered string) {
	t.Helper()
	plain := stripANSI(rendered)
	var widths []int
	for _, line := range strings.Split(strings.TrimRight(plain, "\n"), "\n") {
		if !strings.Contains(line, "│") && !strings.Contains(line, "┐") &&
			!strings.Contains(line, "┘") && !strings.Contains(line, "┤") &&
			!strings.Contains(line, "┌") && !strings.Contains(line, "└") &&
			!strings.Contains(line, "├") {
			continue
		}
		// Measure to last rune (should be a box border char).
		trimmed := strings.TrimRight(line, "\r")
		widths = append(widths, displayWidth(trimmed))
	}
	if len(widths) < 3 {
		t.Fatalf("too few box lines: %q", plain)
	}
	want := widths[0]
	for i, w := range widths {
		if w != want {
			t.Fatalf("staggered border: line %d width %d, want %d\n%s", i, w, want, plain)
		}
	}
}

func TestBoxTitleWithEmDashAligned(t *testing.T) {
	EnableColor(false)
	var buf bytes.Buffer
	// Title alone used to mis-pad because "—" is 3 UTF-8 bytes but 1 column.
	Box(&buf, MnemonicTitle, "")
	rightBorderAligned(t, buf.String())
	// Title row must include padding spaces before the right border.
	plain := stripANSI(buf.String())
	if !strings.Contains(plain, "carefully │") && !strings.Contains(plain, "carefully  │") {
		// After padRight to at least 40, there should be spaces before │
		if !regexp.MustCompile(`carefully\s+│`).MatchString(plain) {
			t.Fatalf("expected padding after title text:\n%s", plain)
		}
	}
}

func TestBoxMnemonicAligned(t *testing.T) {
	EnableColor(false)
	// Use a known 24-word vector (all abandon + art).
	m := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon art"
	var buf bytes.Buffer
	BoxMnemonic(&buf, m)
	rightBorderAligned(t, buf.String())
	lines := FormatMnemonicLines(m)
	if len(lines) != 12 {
		t.Fatalf("rows %d", len(lines))
	}
	w0 := displayWidth(lines[0])
	for i, l := range lines {
		if displayWidth(l) != w0 {
			t.Fatalf("mnemonic row %d width %d want %d (%q)", i, displayWidth(l), w0, l)
		}
	}
}

func TestBoxMnemonicCentered(t *testing.T) {
	EnableColor(false)
	m := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon art"
	block := FormatMnemonicLines(m)
	blockW := displayWidth(block[0])
	for _, l := range block {
		if displayWidth(l) != blockW {
			t.Fatalf("block rows must share width")
		}
	}
	inner := boxInnerWidth(MnemonicTitle, block)
	wantLeft := (inner - blockW) / 2
	wantRight := inner - blockW - wantLeft
	if wantLeft < 1 || wantRight < 1 {
		t.Fatalf("expected spare width both sides: left=%d right=%d inner=%d block=%d",
			wantLeft, wantRight, inner, blockW)
	}
	if abs(wantLeft-wantRight) > 1 {
		t.Fatalf("pad imbalance left=%d right=%d", wantLeft, wantRight)
	}

	// padCenter itself must produce the expected margins.
	sample := padCenter(block[0], inner)
	if displayWidth(sample) != inner {
		t.Fatalf("centered width %d want %d", displayWidth(sample), inner)
	}
	if sample[:wantLeft] != strings.Repeat(" ", wantLeft) {
		t.Fatalf("left pad mismatch")
	}
	if sample[len(sample)-wantRight:] != strings.Repeat(" ", wantRight) {
		t.Fatalf("right pad mismatch")
	}

	var buf bytes.Buffer
	BoxMnemonic(&buf, m)
	rightBorderAligned(t, buf.String())
	plain := stripANSI(buf.String())
	// Every body row: after "│ " come exactly wantLeft spaces, then the fixed block.
	prefix := "│ " + strings.Repeat(" ", wantLeft)
	bodyRows := 0
	for _, line := range strings.Split(plain, "\n") {
		if strings.Contains(line, "BIP-39") || !strings.Contains(line, ".") {
			continue
		}
		if strings.Count(line, "│") < 2 {
			continue
		}
		idx := strings.Index(line, "│")
		if idx < 0 || !strings.HasPrefix(line[idx:], prefix) {
			t.Fatalf("row missing shared left pad (%d):\n  %q\nfull:\n%s", wantLeft, line, plain)
		}
		bodyRows++
	}
	if bodyRows != 12 {
		t.Fatalf("body rows %d", bodyRows)
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func TestBoxPassphraseLongAligned(t *testing.T) {
	EnableColor(false)
	// 12 longest-ish words to stress wrap + border.
	words := make([]string, 12)
	for i := range words {
		words[i] = "abdominal"
	}
	pass := strings.Join(words, " ")
	var buf bytes.Buffer
	BoxPassphrase(&buf, "12-word Diceware passphrase", pass)
	rightBorderAligned(t, buf.String())
	wrapped := FormatPassphraseLines(pass, DefaultBodyWrap)
	if len(wrapped) < 2 {
		t.Fatalf("expected wrap for long phrase, got %v", wrapped)
	}
	// Every wrapped line must fit wrap width.
	for _, l := range wrapped {
		if displayWidth(l) > DefaultBodyWrap {
			t.Fatalf("line too wide: %d %q", displayWidth(l), l)
		}
	}
}

func TestPadRightEmDash(t *testing.T) {
	s := "ab—cd" // em dash
	if displayWidth(s) != 5 {
		t.Fatalf("width %d", displayWidth(s))
	}
	padded := padRight(s, 10)
	if displayWidth(padded) != 10 {
		t.Fatalf("padded width %d (%q)", displayWidth(padded), padded)
	}
	// Byte length of pad must exceed rune width difference.
	if len(padded) <= len(s) {
		t.Fatalf("expected space bytes added: %q", padded)
	}
}

func TestBoxInnerMinWidth(t *testing.T) {
	EnableColor(false)
	var buf bytes.Buffer
	Box(&buf, "hi", "yo")
	rightBorderAligned(t, buf.String())
	// Minimum inner 40 → top border is 40+2 ─ plus corners.
	plain := stripANSI(buf.String())
	first := strings.Split(plain, "\n")[0]
	// "  ┌" + 42*─ + "┐"
	if displayWidth(first) != 2+1+42+1 {
		t.Fatalf("unexpected top width %d: %q", displayWidth(first), first)
	}
}

func ExampleBoxMnemonic() {
	EnableColor(false)
	m := strings.Repeat("abandon ", 23) + "art"
	var buf bytes.Buffer
	BoxMnemonic(&buf, strings.TrimSpace(m))
	// Just ensure it runs; alignment covered above.
	fmt.Print(len(buf.Bytes()) > 0)
	// Output: true
}
