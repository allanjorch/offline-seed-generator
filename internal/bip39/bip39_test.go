package bip39

import (
	"encoding/hex"
	"strings"
	"testing"
)

// BIP-39 test vector (24 words): entropy from the BIP-39 reference suite.
// https://github.com/trezor/python-mnemonic/blob/master/vectors.json
func TestMnemonicFromEntropy_Vector(t *testing.T) {
	// 32-byte entropy → known 24-word mnemonic
	entHex := "0000000000000000000000000000000000000000000000000000000000000000"
	ent, err := hex.DecodeString(entHex)
	if err != nil {
		t.Fatal(err)
	}
	got, err := MnemonicFromEntropy(ent)
	if err != nil {
		t.Fatal(err)
	}
	want := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon art"
	if got != want {
		t.Fatalf("mnemonic mismatch\ngot:  %s\nwant: %s", got, want)
	}
	ok, err := ValidateChecksum(got)
	if err != nil || !ok {
		t.Fatalf("checksum invalid: ok=%v err=%v", ok, err)
	}
}

func TestMnemonicFromEntropy_AnotherVector(t *testing.T) {
	entHex := "7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f"
	ent, err := hex.DecodeString(entHex)
	if err != nil {
		t.Fatal(err)
	}
	got, err := MnemonicFromEntropy(ent)
	if err != nil {
		t.Fatal(err)
	}
	want := "legal winner thank year wave sausage worth useful legal winner thank year wave sausage worth useful legal winner thank year wave sausage worth title"
	if got != want {
		t.Fatalf("mnemonic mismatch\ngot:  %s\nwant: %s", got, want)
	}
}

func TestMnemonicFromEntropy_WrongLength(t *testing.T) {
	_, err := MnemonicFromEntropy(make([]byte, 16))
	if err == nil {
		t.Fatal("expected error for 16-byte entropy")
	}
}

func TestWordlistSize(t *testing.T) {
	if len(Wordlist()) != 2048 {
		t.Fatalf("wordlist size %d", len(Wordlist()))
	}
	// First and last words per BIP-39 English list.
	wl := Wordlist()
	if wl[0] != "abandon" || wl[2047] != "zoo" {
		t.Fatalf("unexpected edges: %q … %q", wl[0], wl[2047])
	}
}

func TestValidateChecksum_BadWord(t *testing.T) {
	_, err := ValidateChecksum("not a real seed phrase at all here go home please stop now end")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateChecksum_WrongCount(t *testing.T) {
	_, err := ValidateChecksum("abandon abandon")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRoundTripRandomish(t *testing.T) {
	// Distinct non-zero entropy
	ent, _ := hex.DecodeString("ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")
	m, err := MnemonicFromEntropy(ent)
	if err != nil {
		t.Fatal(err)
	}
	if len(strings.Fields(m)) != 24 {
		t.Fatalf("word count %d", len(strings.Fields(m)))
	}
	ok, err := ValidateChecksum(m)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}
