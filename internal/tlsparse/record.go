package tlsparse

import (
	"encoding/binary"
	"errors"
	"io"
)

const (
	RecordHeaderLen = 5

	ContentTypeHandshake       = 22
	ContentTypeApplicationData = 23
	ContentTypeChangeCipherSpec = 20
	ContentTypeAlert           = 21
)

var (
	ErrIncompleteHeader = errors.New("incomplete TLS record header")
)

type RecordHeader struct {
	ContentType uint8
	Version     uint16
	Length      uint16
}

func ParseRecordHeader(buf []byte) (RecordHeader, error) {
	if len(buf) < RecordHeaderLen {
		return RecordHeader{}, ErrIncompleteHeader
	}
	return RecordHeader{
		ContentType: buf[0],
		Version:     binary.BigEndian.Uint16(buf[1:3]),
		Length:      binary.BigEndian.Uint16(buf[3:5]),
	}, nil
}

// PeekRecordHeader reads exactly 5 bytes from r, parses them as a TLS record header,
// and returns both the header and the raw bytes so the caller can forward them intact.
func PeekRecordHeader(r io.Reader) (RecordHeader, []byte, error) {
	buf := make([]byte, RecordHeaderLen)
	if _, err := io.ReadFull(r, buf); err != nil {
		return RecordHeader{}, nil, err
	}
	h, err := ParseRecordHeader(buf)
	if err != nil {
		return RecordHeader{}, buf, err
	}
	return h, buf, nil
}
