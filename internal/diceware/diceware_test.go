package diceware

import (
	"crypto/rand"
	"strings"
	"testing"
)

func TestWordlistSize(t *testing.T) {
	if WordlistSize() != 7776 {
		t.Fatalf("got %d", WordlistSize())
	}
}

func TestGenerate(t *testing.T) {
	pass, err := Generate(7, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Fields(pass)
	if len(parts) != 7 {
		t.Fatalf("got %d words: %q", len(parts), pass)
	}
}

func TestGenerateBounds(t *testing.T) {
	if _, err := Generate(1, rand.Reader); err == nil {
		t.Fatal("expected low bound error")
	}
	if _, err := Generate(100, rand.Reader); err == nil {
		t.Fatal("expected high bound error")
	}
}

func TestEstimatedBits(t *testing.T) {
	if EstimatedBits(6) < 70 || EstimatedBits(6) > 80 {
		t.Fatalf("unexpected bits: %f", EstimatedBits(6))
	}
}
