package auth

import (
	"testing"
	"time"
)

func TestComputeAndVerifyAuthTag(t *testing.T) {
	transcriptHash := []byte("fake-transcript-hash-for-testing-xx")
	sharedKey := []byte("super-secret-shared-key")

	tag := ComputeAuthTag(transcriptHash, sharedKey)
	if len(tag) != 32 {
		t.Fatalf("expected 32-byte tag, got %d", len(tag))
	}

	if !VerifyAuthTag(transcriptHash, sharedKey, tag) {
		t.Error("auth tag verification failed for valid tag")
	}

	// Wrong key should fail
	if VerifyAuthTag(transcriptHash, []byte("wrong-key"), tag) {
		t.Error("auth tag verification should fail with wrong key")
	}

	// Wrong transcript should fail
	if VerifyAuthTag([]byte("wrong-transcript"), sharedKey, tag) {
		t.Error("auth tag verification should fail with wrong transcript")
	}

	// Tampered tag should fail
	tampered := make([]byte, len(tag))
	copy(tampered, tag)
	tampered[0] ^= 0xff
	if VerifyAuthTag(transcriptHash, sharedKey, tampered) {
		t.Error("auth tag verification should fail with tampered tag")
	}
}

func TestSerializeDeserialize(t *testing.T) {
	frame := &AuthFrame{
		Version:   AuthFrameVersion1,
		Timestamp: time.Now().Unix(),
		ClientID:  []byte("test-client-001"),
		AuthTag:   make([]byte, AuthTagLen),
	}

	data, err := frame.Serialize()
	if err != nil {
		t.Fatalf("serialize error: %v", err)
	}

	parsed, err := Deserialize(data)
	if err != nil {
		t.Fatalf("deserialize error: %v", err)
	}

	if parsed.Version != frame.Version {
		t.Errorf("version mismatch: %d != %d", parsed.Version, frame.Version)
	}
	if parsed.Timestamp != frame.Timestamp {
		t.Errorf("timestamp mismatch: %d != %d", parsed.Timestamp, frame.Timestamp)
	}
	if string(parsed.ClientID) != string(frame.ClientID) {
		t.Errorf("client_id mismatch: %s != %s", parsed.ClientID, frame.ClientID)
	}
}

func TestDeserializeTooShort(t *testing.T) {
	_, err := Deserialize([]byte{0x01, 0x00})
	if err == nil {
		t.Error("expected error for short data")
	}
}

func TestDeserializeWrongVersion(t *testing.T) {
	data := make([]byte, AuthFrameMinLen)
	data[0] = 0x99 // bad version
	_, err := Deserialize(data)
	if err == nil {
		t.Error("expected error for wrong version")
	}
}

func TestReplayCache(t *testing.T) {
	rc := NewReplayCache(5 * time.Second)

	tag := []byte("auth-tag-for-replay-test-12345678")

	if !rc.CheckAndStore(tag) {
		t.Error("first use should be accepted")
	}
	if rc.CheckAndStore(tag) {
		t.Error("replay should be rejected")
	}
}

func TestReplayCacheExpired(t *testing.T) {
	rc := NewReplayCache(1 * time.Nanosecond)

	tag := []byte("auth-tag-expiry-test-1234567890123")

	if !rc.CheckAndStore(tag) {
		t.Error("first use should be accepted")
	}

	time.Sleep(10 * time.Millisecond)

	if !rc.CheckAndStore(tag) {
		t.Error("expired tag should be accepted again")
	}
}

func TestTranscriptHasher(t *testing.T) {
	h := NewTranscriptHasher()

	// Sum before feeding should fail
	_, err := h.Sum()
	if err == nil {
		t.Error("expected error when transcript incomplete")
	}

	h.FeedClientHello([]byte("client-hello-bytes"))
	_, err = h.Sum()
	if err == nil {
		t.Error("expected error when only ClientHello fed")
	}

	h.FeedServerHello([]byte("server-hello-bytes"))
	hash, err := h.Sum()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hash) != 32 {
		t.Errorf("expected 32-byte hash, got %d", len(hash))
	}
}
