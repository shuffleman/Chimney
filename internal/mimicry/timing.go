package mimicry

import (
	"math/rand"
	"time"
)

// TimingModel generates realistic inter-packet timing to resist behavioral DPI.
type TimingModel struct {
	rng        *rand.Rand
	baseRTT    time.Duration
	jitterMax  time.Duration
}

func NewTimingModel(baseRTT time.Duration) *TimingModel {
	return &TimingModel{
		rng:       rand.New(rand.NewSource(time.Now().UnixNano())),
		baseRTT:   baseRTT,
		jitterMax: baseRTT / 10,
	}
}

// PacingDelay returns a delay to simulate packet pacing.
// The delay is a random fraction of the base RTT.
func (t *TimingModel) PacingDelay() time.Duration {
	if t.baseRTT <= 0 {
		return 0
	}
	jitter := time.Duration(t.rng.Int63n(int64(t.jitterMax)))
	return t.baseRTT/4 + jitter - t.jitterMax/2
}

// ThinkTime returns a random "think time" delay between bursts,
// simulating a user reading a page before the next request.
func (t *TimingModel) ThinkTime() time.Duration {
	// Exponential distribution with mean ~500ms, capped at 3s
	ms := t.rng.ExpFloat64() * 500
	if ms > 3000 {
		ms = 3000
	}
	return time.Duration(ms) * time.Millisecond
}

// BurstInterval returns the inter-packet interval within a burst.
// Typically 0-20ms for small burst packets.
func (t *TimingModel) BurstInterval() time.Duration {
	return time.Duration(t.rng.Intn(20)) * time.Millisecond
}
