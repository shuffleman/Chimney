package transport

import (
	"bytes"
	"testing"
)

func TestSerializeDeserializeFrame(t *testing.T) {
	frame := &CovertFrame{
		Type:    FrameTypeData,
		Payload: []byte("hello world"),
	}

	data, err := frame.Serialize()
	if err != nil {
		t.Fatalf("serialize error: %v", err)
	}

	parsed, err := DeserializeFrame(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("deserialize error: %v", err)
	}

	if parsed.Type != FrameTypeData {
		t.Errorf("expected type %d, got %d", FrameTypeData, parsed.Type)
	}
	if string(parsed.Payload) != "hello world" {
		t.Errorf("payload mismatch: %s", parsed.Payload)
	}
}

func TestFrameTooLarge(t *testing.T) {
	frame := &CovertFrame{
		Type:    FrameTypeData,
		Payload: make([]byte, MaxPayloadLen+1),
	}
	_, err := frame.Serialize()
	if err != ErrFrameTooLarge {
		t.Errorf("expected ErrFrameTooLarge, got %v", err)
	}
}

func TestEmptyPayloadFrame(t *testing.T) {
	frame := &CovertFrame{
		Type:    FrameTypeClose,
		Payload: nil,
	}

	data, err := frame.Serialize()
	if err != nil {
		t.Fatalf("serialize error: %v", err)
	}

	if len(data) != FrameHeaderLen {
		t.Errorf("expected %d bytes for empty frame, got %d", FrameHeaderLen, len(data))
	}

	parsed, err := DeserializeFrame(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("deserialize error: %v", err)
	}
	if parsed.Type != FrameTypeClose {
		t.Errorf("expected close frame, got type %d", parsed.Type)
	}
	if len(parsed.Payload) != 0 {
		t.Errorf("expected empty payload, got %d bytes", len(parsed.Payload))
	}
}

func TestSessionStateTransitions(t *testing.T) {
	s := NewSessionState()

	if s.Mode() != ModePassthrough {
		t.Error("initial mode should be passthrough")
	}
	if s.AuthVerified() {
		t.Error("initial auth should not be verified")
	}

	s.TransitionToCovert()
	if s.Mode() != ModeCovert {
		t.Error("mode should be covert after transition")
	}
	if !s.AuthVerified() {
		t.Error("auth should be verified after transition")
	}

	s2 := NewSessionState()
	s2.StayPassthrough()
	if s2.Mode() != ModePassthrough {
		t.Error("mode should remain passthrough")
	}
	if s2.AuthVerified() {
		t.Error("auth should not be verified after stay passthrough")
	}
}
