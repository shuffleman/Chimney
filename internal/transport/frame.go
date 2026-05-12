package transport

import (
	"encoding/binary"
	"errors"
	"io"
)

const (
	// FrameHeaderLen is the length of the covert frame header.
	// [type:1][length:4]
	FrameHeaderLen = 5

	// FrameTypeData carries user data.
	FrameTypeData uint8 = 0
	// FrameTypePadding carries padding bytes to disguise traffic patterns.
	FrameTypePadding uint8 = 1
	// FrameTypeClose signals session teardown.
	FrameTypeClose uint8 = 2
)

var (
	ErrInvalidFrameType = errors.New("invalid frame type")
	ErrFrameTooLarge    = errors.New("frame payload too large")
)

// MaxPayloadLen is the maximum payload size for a single covert frame
// (TLS record max is 16384, minus our 5-byte header).
const MaxPayloadLen = 16384 - FrameHeaderLen

// CovertFrame represents a single data frame in the covert transport.
type CovertFrame struct {
	Type    uint8
	Payload []byte
}

// Serialize writes the frame as: [type:1][length:4][payload:N]
func (f *CovertFrame) Serialize() ([]byte, error) {
	if len(f.Payload) > MaxPayloadLen {
		return nil, ErrFrameTooLarge
	}

	buf := make([]byte, FrameHeaderLen+len(f.Payload))
	buf[0] = f.Type
	binary.BigEndian.PutUint32(buf[1:5], uint32(len(f.Payload)))
	copy(buf[FrameHeaderLen:], f.Payload)
	return buf, nil
}

// DeserializeFrame reads a complete covert frame from the reader.
func DeserializeFrame(r io.Reader) (*CovertFrame, error) {
	header := make([]byte, FrameHeaderLen)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, err
	}

	frameType := header[0]
	payloadLen := binary.BigEndian.Uint32(header[1:5])

	if frameType > FrameTypeClose {
		return nil, ErrInvalidFrameType
	}
	if payloadLen > MaxPayloadLen {
		return nil, ErrFrameTooLarge
	}

	payload := make([]byte, payloadLen)
	if payloadLen > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return nil, err
		}
	}

	return &CovertFrame{Type: frameType, Payload: payload}, nil
}
