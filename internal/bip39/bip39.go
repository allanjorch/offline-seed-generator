// Package bip39 generates BIP-39 mnemonics from entropy.
// Implementation follows BIP-39: https://github.com/bitcoin/bips/blob/master/bip-0039.mediawiki
// English wordlist only (2048 words). No external dependencies.
package bip39

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"strings"
)

//go:embed wordlist.txt
var wordlistFS embed.FS

// WordCount for a 24-word mnemonic (256 bits of entropy + 8-bit checksum).
const WordCount = 24

// EntropyBytes is the number of raw entropy bytes for a 24-word seed (256 bits).
const EntropyBytes = 32

var words []string

func init() {
	data, err := wordlistFS.ReadFile("wordlist.txt")
	if err != nil {
		panic("bip39: failed to load embedded wordlist: " + err.Error())
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2048 {
		panic(fmt.Sprintf("bip39: wordlist must have 2048 words, got %d", len(lines)))
	}
	words = make([]string, 2048)
	for i, line := range lines {
		words[i] = strings.TrimSpace(line)
	}
}

// MnemonicFromEntropy converts exactly 32 bytes of entropy into a 24-word BIP-39 mnemonic.
// entropy must be cryptographically strong; this function only applies the BIP-39 checksum mapping.
func MnemonicFromEntropy(entropy []byte) (string, error) {
	if len(entropy) != EntropyBytes {
		return "", fmt.Errorf("bip39: need %d bytes of entropy, got %d", EntropyBytes, len(entropy))
	}

	// Checksum: first ENT/32 bits of SHA-256(entropy). For ENT=256, that is 8 bits.
	hash := sha256.Sum256(entropy)
	checksum := hash[0]

	// 256 entropy bits + 8 checksum bits = 264 bits = 24 × 11-bit indices.
	bits := make([]byte, 0, EntropyBytes+1)
	bits = append(bits, entropy...)
	bits = append(bits, checksum)

	indices := make([]int, WordCount)
	for i := 0; i < WordCount; i++ {
		// Extract 11 bits starting at bit offset i*11.
		bitOffset := i * 11
		indices[i] = extract11Bits(bits, bitOffset)
	}

	out := make([]string, WordCount)
	for i, idx := range indices {
		if idx < 0 || idx >= 2048 {
			return "", fmt.Errorf("bip39: invalid word index %d", idx)
		}
		out[i] = words[idx]
	}
	return strings.Join(out, " "), nil
}

// extract11Bits reads 11 bits from data starting at bitOffset (MSB-first within each byte).
func extract11Bits(data []byte, bitOffset int) int {
	var value int
	for i := 0; i < 11; i++ {
		byteIndex := (bitOffset + i) / 8
		bitInByte := 7 - ((bitOffset + i) % 8) // MSB first
		bit := (data[byteIndex] >> bitInByte) & 1
		value = (value << 1) | int(bit)
	}
	return value
}

// ValidateChecksum checks that a space-separated mnemonic has a valid BIP-39 checksum.
// Used for the optional verification step in the wizard.
func ValidateChecksum(mnemonic string) (bool, error) {
	parts := strings.Fields(mnemonic)
	if len(parts) != WordCount {
		return false, fmt.Errorf("bip39: expected %d words, got %d", WordCount, len(parts))
	}

	indexOf := make(map[string]int, 2048)
	for i, w := range words {
		indexOf[w] = i
	}

	indices := make([]int, WordCount)
	for i, p := range parts {
		idx, ok := indexOf[p]
		if !ok {
			return false, fmt.Errorf("bip39: unknown word %q", p)
		}
		indices[i] = idx
	}

	// Reconstruct 264 bits, split into 256 entropy + 8 checksum.
	bitBuf := make([]byte, 33) // 264 bits
	for i, idx := range indices {
		for b := 0; b < 11; b++ {
			bitPos := i*11 + b
			bit := (idx >> (10 - b)) & 1
			byteIndex := bitPos / 8
			bitInByte := 7 - (bitPos % 8)
			if bit == 1 {
				bitBuf[byteIndex] |= 1 << bitInByte
			}
		}
	}

	entropy := bitBuf[:32]
	storedChecksum := bitBuf[32]
	hash := sha256.Sum256(entropy)
	expected := hash[0]
	return storedChecksum == expected, nil
}

// Wordlist returns a copy of the embedded English wordlist (for tests / inspection).
func Wordlist() []string {
	out := make([]string, len(words))
	copy(out, words)
	return out
}
