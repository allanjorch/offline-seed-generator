package entropy

import (
	"testing"
	"time"
)

func TestPoolReadyAfterEnoughKeys(t *testing.T) {
	p, err := NewPool(50) // low target for unit test
	if err != nil {
		t.Fatal(err)
	}
	if p.Ready() {
		t.Fatal("should not be ready immediately from system mix alone")
	}
	base := time.Now()
	for i := 0; i < 200; i++ {
		p.AddKeystroke(rune('a'+i%26), base.Add(time.Duration(i)*3*time.Millisecond))
	}
	if !p.Ready() {
		t.Fatalf("expected ready, got %.1f / %.1f", p.EstimatedBits(), p.TargetBits())
	}
	buf := make([]byte, 32)
	n, err := p.Read(buf)
	if err != nil || n != 32 {
		t.Fatalf("read: n=%d err=%v", n, err)
	}
	// Two reads should not be identical (fresh salt + system mix).
	buf2 := make([]byte, 32)
	_, _ = p.Read(buf2)
	same := true
	for i := range buf {
		if buf[i] != buf2[i] {
			same = false
			break
		}
	}
	if same {
		t.Fatal("two pool reads produced identical output")
	}
}

func TestProgress(t *testing.T) {
	p, _ := NewPool(100)
	if p.Progress() != 0 {
		t.Fatalf("progress %f", p.Progress())
	}
	p.AddKeystroke('x', time.Now())
	if p.Progress() <= 0 {
		t.Fatal("progress should increase")
	}
}
