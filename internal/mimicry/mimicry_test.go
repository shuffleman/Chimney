package mimicry

import (
	"testing"
	"time"
)

func TestPadBasic(t *testing.T) {
	e := NewPaddingEngine()

	input := []byte("hello")
	padded := e.Pad(input, 64)

	if len(padded) < len(input) {
		t.Error("padded should not be shorter than input")
	}
	if len(padded)%64 != 0 {
		t.Errorf("padded length %d should be a multiple of block size 64", len(padded))
	}
	if string(padded[:len(input)]) != "hello" {
		t.Error("padded should preserve original data")
	}
}

func TestPadEmpty(t *testing.T) {
	e := NewPaddingEngine()
	padded := e.Pad([]byte{}, 64)
	if len(padded) == 0 {
		t.Error("empty input should still produce padding")
	}
}

func TestPadDefaultBlockSize(t *testing.T) {
	e := NewPaddingEngine()
	padded := e.Pad([]byte{0x01}, 0)
	if len(padded)%64 != 0 {
		t.Errorf("expected multiple of 64, got %d", len(padded))
	}
}

func TestStrip(t *testing.T) {
	e := NewPaddingEngine()
	input := make([]byte, 100)
	padded := e.Pad(input, 64)
	stripped := e.Strip(padded, 100)
	if len(stripped) != 100 {
		t.Errorf("expected 100 bytes, got %d", len(stripped))
	}
}

func TestTimingModelPacingDelay(t *testing.T) {
	tm := NewTimingModel(100 * time.Millisecond)
	for i := 0; i < 50; i++ {
		d := tm.PacingDelay()
		if d < 0 {
			t.Errorf("pacing delay should be non-negative, got %v", d)
		}
	}
}

func TestTimingModelZeroBase(t *testing.T) {
	tm := NewTimingModel(0)
	if tm.PacingDelay() != 0 {
		t.Error("zero base RTT should produce zero pacing delay")
	}
}

func TestTimingModelThinkTime(t *testing.T) {
	tm := NewTimingModel(100 * time.Millisecond)
	for i := 0; i < 50; i++ {
		d := tm.ThinkTime()
		if d <= 0 {
			t.Error("think time should be positive")
		}
		if d > 3*time.Second {
			t.Errorf("think time should not exceed 3s, got %v", d)
		}
	}
}

func TestTimingModelBurstInterval(t *testing.T) {
	tm := NewTimingModel(100 * time.Millisecond)
	for i := 0; i < 50; i++ {
		d := tm.BurstInterval()
		if d < 0 {
			t.Error("burst interval should be non-negative")
		}
		if d >= 20*time.Millisecond {
			t.Errorf("burst interval should be < 20ms, got %v", d)
		}
	}
}
