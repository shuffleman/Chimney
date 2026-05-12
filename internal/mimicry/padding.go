package mimicry

import (
	"math/rand"
	"time"
)

// PaddingEngine adds random padding to data frames to avoid size-based detection.
type PaddingEngine struct {
	rng *rand.Rand
}

func NewPaddingEngine() *PaddingEngine {
	return &PaddingEngine{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Pad adds random padding to the payload. The total length is rounded up
// to the nearest blockSize with a small random jitter.
func (p *PaddingEngine) Pad(payload []byte, blockSize int) []byte {
	if blockSize <= 0 {
		blockSize = 64
	}

	baseLen := len(payload)
	// Round up to next block boundary
	paddedLen := ((baseLen / blockSize) + 1) * blockSize

	// Add random jitter: 0 to 3 extra blocks
	jitterBlocks := p.rng.Intn(4)
	paddedLen += jitterBlocks * blockSize

	if paddedLen == baseLen {
		return payload
	}

	result := make([]byte, paddedLen)
	copy(result, payload)

	// Fill padding with random bytes (not zeros to avoid patterns)
	p.rng.Read(result[baseLen:])

	return result
}

// Strip removes padding from a payload by reading the embedded length prefix.
// For now this is a no-op since frame deserialization handles payload boundaries.
func (p *PaddingEngine) Strip(padded []byte, actualLen int) []byte {
	if actualLen >= len(padded) {
		return padded
	}
	return padded[:actualLen]
}
