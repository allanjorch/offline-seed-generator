// Package entropy collects and mixes user-driven and system entropy for key generation.
//
// Design (conservative, transparent):
//   - Primary fresh entropy: keyboard timing + keystroke content
//   - Baseline / mixing: Go crypto/rand (portable CSPRNG)
//   - Accounting deliberately under-credits user input so the UI threshold is hard to hit by accident
//   - Output bytes are derived via HKDF-SHA256 over the full transcript + system randomness
//
// We never generate secrets until EstimatedBits() >= the configured target.
package entropy

import (
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"sync"
	"time"
)

// DefaultTargetBits is well above 256 bits of conservatively estimated user entropy.
const DefaultTargetBits = 320

// Conservative credits (bits). These are intentionally low.
const (
	// Bits per inter-keystroke interval (human timing is noisy but not unlimited).
	bitsPerInterval = 1.0
	// Bits credited for the character itself (typing may be predictable English).
	bitsPerKey = 0.5
	// Cap on total user-estimated bits so we still mix crypto/rand heavily.
	// (No hard cap on collection — only on what we claim.)
)

// Event is one entropy contribution (keystroke or system mix-in).
type Event struct {
	Kind      string // "key", "sys"
	At        time.Time
	Rune      rune // for key events; 0 otherwise
	SysBytes  int  // for sys events
}

// Pool accumulates entropy contributions and produces cryptographically mixed output.
type Pool struct {
	mu sync.Mutex

	h            hash.Hash // running SHA-256 of all contributions
	events       int
	keystrokes   int
	lastKeyAt    time.Time
	estimated    float64 // conservatively estimated bits from user input only
	targetBits   float64
	sysBytesRead int
}

// NewPool creates a pool with the given target estimated-user-bits threshold.
// It immediately mixes a block of system CSPRNG bytes so the pool is never empty.
func NewPool(targetBits float64) (*Pool, error) {
	if targetBits <= 0 {
		targetBits = DefaultTargetBits
	}
	p := &Pool{
		h:          sha256.New(),
		targetBits: targetBits,
	}
	if err := p.MixSystem(64); err != nil {
		return nil, err
	}
	return p, nil
}

// MixSystem reads n bytes from crypto/rand and folds them into the pool.
// System bits are NOT added to EstimatedBits (we only count user contribution toward the gate).
func (p *Pool) MixSystem(n int) error {
	if n <= 0 {
		return nil
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return fmt.Errorf("entropy: crypto/rand: %w", err)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.writeDomain("sys")
	_ = binary.Write(p.h, binary.BigEndian, uint32(n))
	_, _ = p.h.Write(buf)
	p.sysBytesRead += n
	p.events++
	return nil
}

// AddKeystroke records a key press: both the character and timing since the previous key.
func (p *Pool) AddKeystroke(r rune, at time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.writeDomain("key")
	var deltaNs int64
	if !p.lastKeyAt.IsZero() {
		deltaNs = at.Sub(p.lastKeyAt).Nanoseconds()
		if deltaNs < 0 {
			deltaNs = 0
		}
		// Credit timing entropy only after the first key.
		p.estimated += bitsPerInterval
	}
	p.lastKeyAt = at
	_ = binary.Write(p.h, binary.BigEndian, deltaNs)
	_ = binary.Write(p.h, binary.BigEndian, int32(r))
	_ = binary.Write(p.h, binary.BigEndian, at.UnixNano())

	p.estimated += bitsPerKey
	p.keystrokes++
	p.events++
}

// EstimatedBits returns conservatively estimated bits from user keystrokes only.
func (p *Pool) EstimatedBits() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.estimated
}

// TargetBits returns the configured threshold.
func (p *Pool) TargetBits() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.targetBits
}

// Progress returns estimated/target in [0, 1+] (may exceed 1 if user keeps typing).
func (p *Pool) Progress() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.targetBits <= 0 {
		return 1
	}
	return p.estimated / p.targetBits
}

// Ready reports whether estimated user entropy meets the target.
func (p *Pool) Ready() bool {
	return p.EstimatedBits() >= p.TargetBits()
}

// Keystrokes returns how many keys have been recorded.
func (p *Pool) Keystrokes() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.keystrokes
}

// Stats is a snapshot for UI display.
type Stats struct {
	EstimatedBits float64
	TargetBits    float64
	Keystrokes    int
	SysBytes      int
	Events        int
	Ready         bool
}

// Snapshot returns current pool stats.
func (p *Pool) Snapshot() Stats {
	p.mu.Lock()
	defer p.mu.Unlock()
	return Stats{
		EstimatedBits: p.estimated,
		TargetBits:    p.targetBits,
		Keystrokes:    p.keystrokes,
		SysBytes:      p.sysBytesRead,
		Events:        p.events,
		Ready:         p.estimated >= p.targetBits,
	}
}

// Read derives up to len(b) cryptographically strong bytes from the pool via HKDF-SHA256.
// It always mixes fresh crypto/rand into the HKDF salt so repeated reads diverge.
// The pool must be Ready() before calling Read for secret generation (enforced by callers).
func (p *Pool) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}

	// Fresh system salt each read.
	salt := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return 0, fmt.Errorf("entropy: salt: %w", err)
	}

	p.mu.Lock()
	// Snapshot the current transcript hash without destroying it.
	sum := p.h.Sum(nil)
	// Also fold this read request into the running hash so subsequent reads bind prior use.
	p.writeDomain("read")
	_ = binary.Write(p.h, binary.BigEndian, uint32(len(b)))
	_, _ = p.h.Write(salt)
	p.mu.Unlock()

	// Mix additional system IKM.
	sys := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, sys); err != nil {
		return 0, fmt.Errorf("entropy: ikm sys: %w", err)
	}
	ikm := append(append([]byte{}, sum...), sys...)

	out, err := hkdf.Key(sha256.New, ikm, salt, "offline-seed-generator/v1", len(b))
	if err != nil {
		return 0, fmt.Errorf("entropy: hkdf: %w", err)
	}
	copy(b, out)
	// Best-effort wipe of intermediates (Go GC still applies; live power-off is the real mitigation).
	for i := range out {
		out[i] = 0
	}
	for i := range ikm {
		ikm[i] = 0
	}
	for i := range sum {
		sum[i] = 0
	}
	return len(b), nil
}

// Reader returns an io.Reader that pulls from the pool (for diceware rand.Int, etc.).
func (p *Pool) Reader() io.Reader {
	return &poolReader{p: p}
}

type poolReader struct {
	p *Pool
}

func (r *poolReader) Read(b []byte) (int, error) {
	return r.p.Read(b)
}

func (p *Pool) writeDomain(label string) {
	// Caller must hold p.mu.
	_, _ = p.h.Write([]byte{0})
	_, _ = p.h.Write([]byte(label))
	_, _ = p.h.Write([]byte{0})
}
