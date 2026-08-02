// Package diceware generates Diceware-style passphrases using the EFF Long Wordlist.
package diceware

import (
	"crypto/rand"
	"embed"
	"fmt"
	"io"
	"math/big"
	"strings"
)

//go:embed wordlist.txt
var wordlistFS embed.FS

// DefaultWordCount is the default passphrase length (middle of the 6–8 range).
const DefaultWordCount = 7

// MinWordCount / MaxWordCount bound interactive and CLI passphrase length.
const (
	MinWordCount = 4
	MaxWordCount = 12
)

// BitsPerWord is log2(7776) ≈ 12.925 bits of entropy per word.
const BitsPerWord = 12.925

var words []string

func init() {
	data, err := wordlistFS.ReadFile("wordlist.txt")
	if err != nil {
		panic("diceware: failed to load embedded wordlist: " + err.Error())
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 7776 {
		panic(fmt.Sprintf("diceware: wordlist must have 7776 words, got %d", len(lines)))
	}
	words = make([]string, 7776)
	for i, line := range lines {
		words[i] = strings.TrimSpace(line)
	}
}

// Generate produces a passphrase of n words, sampled uniformly from the EFF Long list.
// random is typically crypto/rand.Reader or an entropy.Pool reader.
func Generate(n int, random io.Reader) (string, error) {
	if n < MinWordCount || n > MaxWordCount {
		return "", fmt.Errorf("diceware: word count must be %d–%d, got %d", MinWordCount, MaxWordCount, n)
	}
	if random == nil {
		random = rand.Reader
	}

	listSize := big.NewInt(int64(len(words)))
	chosen := make([]string, n)
	for i := 0; i < n; i++ {
		idx, err := rand.Int(random, listSize)
		if err != nil {
			return "", fmt.Errorf("diceware: random index: %w", err)
		}
		chosen[i] = words[idx.Int64()]
	}
	return strings.Join(chosen, " "), nil
}

// EstimatedBits returns approximate entropy for n words.
func EstimatedBits(n int) float64 {
	return float64(n) * BitsPerWord
}

// WordlistSize returns the number of words in the embedded list.
func WordlistSize() int {
	return len(words)
}
