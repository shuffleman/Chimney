package tlsparse

import (
	"bytes"
	"testing"
)

func TestParseRecordHeader(t *testing.T) {
	// Valid TLS 1.2 Application Data record header
	buf := []byte{0x17, 0x03, 0x03, 0x00, 0x10}
	h, err := ParseRecordHeader(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h.ContentType != ContentTypeApplicationData {
		t.Errorf("expected content type %d, got %d", ContentTypeApplicationData, h.ContentType)
	}
	if h.Version != 0x0303 {
		t.Errorf("expected version 0x0303, got 0x%04x", h.Version)
	}
	if h.Length != 16 {
		t.Errorf("expected length 16, got %d", h.Length)
	}
}

func TestParseRecordHeaderTooShort(t *testing.T) {
	buf := []byte{0x17, 0x03, 0x03}
	_, err := ParseRecordHeader(buf)
	if err != ErrIncompleteHeader {
		t.Errorf("expected ErrIncompleteHeader, got %v", err)
	}
}

func TestPeekRecordHeader(t *testing.T) {
	data := []byte{0x16, 0x03, 0x01, 0x00, 0x20}
	data = append(data, make([]byte, 0x20)...)

	h, raw, err := PeekRecordHeader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h.ContentType != ContentTypeHandshake {
		t.Errorf("expected handshake, got %d", h.ContentType)
	}
	if len(raw) != RecordHeaderLen {
		t.Errorf("expected %d raw bytes, got %d", RecordHeaderLen, len(raw))
	}
	if !bytes.Equal(raw, data[:RecordHeaderLen]) {
		t.Error("raw bytes do not match original header")
	}
}

func TestHandshakeDetector(t *testing.T) {
	d := NewHandshakeDetector()

	if d.IsComplete() {
		t.Error("should not be complete initially")
	}

	// Feed handshake records
	if !d.Feed(RecordHeader{ContentType: ContentTypeHandshake}) {
		t.Error("handshake record should return true")
	}
	if !d.Feed(RecordHeader{ContentType: ContentTypeChangeCipherSpec}) {
		t.Error("CCS record should return true")
	}

	// First app data completes the handshake
	if d.Feed(RecordHeader{ContentType: ContentTypeApplicationData}) {
		t.Error("app data after handshake should return false")
	}
	if !d.IsComplete() {
		t.Error("should be complete after app data")
	}

	// Subsequent records should return false
	if d.Feed(RecordHeader{ContentType: ContentTypeHandshake}) {
		t.Error("records after completion should return false")
	}
}
