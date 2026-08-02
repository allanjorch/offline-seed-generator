package ui

import (
	"bytes"
	"strings"
	"testing"
)

func TestFprintRawInsertsCR(t *testing.T) {
	var buf bytes.Buffer
	FprintRaw(&buf, "hello\nworld\n")
	got := buf.String()
	if got != "hello\r\nworld\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestFprintRawPreservesExistingCRLF(t *testing.T) {
	var buf bytes.Buffer
	FprintRaw(&buf, "a\r\nb")
	if buf.String() != "a\r\nb" {
		t.Fatalf("got %q", buf.String())
	}
}

func TestWrapNoColorEmpty(t *testing.T) {
	// When colors disabled, wrap is identity.
	EnableColor(false)
	if Wrap("\033[31m", "x") != "x" {
		t.Fatal("expected plain when color off")
	}
	if !strings.Contains(Bold("x")+Dim("y"), "x") {
		t.Fatal("unexpected")
	}
}
