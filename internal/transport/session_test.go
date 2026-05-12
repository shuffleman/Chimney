package transport

import (
	"testing"
)

func TestNewSessionState(t *testing.T) {
	s := NewSessionState()
	if s.Mode() != ModePassthrough {
		t.Error("new session should be in passthrough mode")
	}
	if s.AuthVerified() {
		t.Error("new session should not be auth verified")
	}
}

func TestTransitionToCovert(t *testing.T) {
	s := NewSessionState()
	s.TransitionToCovert()
	if s.Mode() != ModeCovert {
		t.Error("should be in covert mode after transition")
	}
	if !s.AuthVerified() {
		t.Error("should be auth verified after transition")
	}
}

func TestStayPassthrough(t *testing.T) {
	s := NewSessionState()
	s.StayPassthrough()
	if s.Mode() != ModePassthrough {
		t.Error("should stay in passthrough mode")
	}
	if s.AuthVerified() {
		t.Error("should not be auth verified")
	}
}
