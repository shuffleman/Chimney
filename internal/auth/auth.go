package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"time"
)

const (
	AuthFrameMinLen    = 1 + 8 + 4 + 32 // version + timestamp + client_id_len + auth_tag
	AuthFrameVersion1  = 1
	AuthTagLen         = 32
	MaxClientIDLen     = 256
)

// AuthFrame represents the covert authentication message embedded in TLS Application Data.
type AuthFrame struct {
	Version   uint8
	Timestamp int64
	ClientID  []byte
	AuthTag   []byte
}

// ComputeTranscriptHash computes SHA-256 over the concatenation of raw ClientHello
// and ServerHello bytes observed during handshake forwarding.
func ComputeTranscriptHash(clientHello, serverHello []byte) []byte {
	h := sha256.New()
	h.Write(clientHello)
	h.Write(serverHello)
	return h.Sum(nil)
}

// ComputeAuthTag generates the HMAC-SHA256 authentication tag.
// auth_tag = HMAC-SHA256(transcript_hash, shared_key)
func ComputeAuthTag(transcriptHash, sharedKey []byte) []byte {
	mac := hmac.New(sha256.New, sharedKey)
	mac.Write(transcriptHash)
	return mac.Sum(nil)
}

// VerifyAuthTag checks if the provided auth tag matches the expected value.
func VerifyAuthTag(transcriptHash, sharedKey, providedTag []byte) bool {
	expected := ComputeAuthTag(transcriptHash, sharedKey)
	return hmac.Equal(expected, providedTag)
}

// Serialize serializes an AuthFrame into bytes indistinguishable from a normal HTTP POST body.
// Frame layout: [version:1][timestamp:8][client_id_len:4][client_id:N][auth_tag:32]
func (f *AuthFrame) Serialize() ([]byte, error) {
	if len(f.ClientID) > MaxClientIDLen {
		return nil, fmt.Errorf("client_id too long: %d", len(f.ClientID))
	}
	if len(f.AuthTag) != AuthTagLen {
		return nil, fmt.Errorf("auth_tag must be %d bytes", AuthTagLen)
	}

	totalLen := 1 + 8 + 4 + len(f.ClientID) + AuthTagLen
	buf := make([]byte, totalLen)

	offset := 0
	buf[offset] = f.Version
	offset++

	binary.BigEndian.PutUint64(buf[offset:], uint64(f.Timestamp))
	offset += 8

	binary.BigEndian.PutUint32(buf[offset:], uint32(len(f.ClientID)))
	offset += 4

	copy(buf[offset:], f.ClientID)
	offset += len(f.ClientID)

	copy(buf[offset:], f.AuthTag)

	return buf, nil
}

// Deserialize parses bytes into an AuthFrame.
func Deserialize(data []byte) (*AuthFrame, error) {
	if len(data) < AuthFrameMinLen {
		return nil, fmt.Errorf("data too short: %d < %d", len(data), AuthFrameMinLen)
	}

	offset := 0
	version := data[offset]
	offset++

	if version != AuthFrameVersion1 {
		return nil, fmt.Errorf("unsupported auth frame version: %d", version)
	}

	timestamp := int64(binary.BigEndian.Uint64(data[offset:]))
	offset += 8

	clientIDLen := int(binary.BigEndian.Uint32(data[offset:]))
	offset += 4

	if clientIDLen > MaxClientIDLen {
		return nil, fmt.Errorf("client_id too long: %d", clientIDLen)
	}

	if offset+clientIDLen+AuthTagLen > len(data) {
		return nil, fmt.Errorf("data truncated")
	}

	clientID := make([]byte, clientIDLen)
	copy(clientID, data[offset:offset+clientIDLen])
	offset += clientIDLen

	authTag := make([]byte, AuthTagLen)
	copy(authTag, data[offset:offset+AuthTagLen])

	return &AuthFrame{
		Version:   version,
		Timestamp: timestamp,
		ClientID:  clientID,
		AuthTag:   authTag,
	}, nil
}

// ReplayCache tracks recently seen auth tags to prevent replay attacks.
type ReplayCache struct {
	entries map[string]time.Time
	window  time.Duration
}

func NewReplayCache(window time.Duration) *ReplayCache {
	return &ReplayCache{
		entries: make(map[string]time.Time),
		window:  window,
	}
}

// CheckAndStore returns false if the auth tag has been seen within the replay window.
// If not seen, it stores the tag and returns true.
func (rc *ReplayCache) CheckAndStore(authTag []byte) bool {
	key := string(authTag)
	if seenAt, ok := rc.entries[key]; ok {
		if time.Since(seenAt) < rc.window {
			return false
		}
	}
	rc.entries[key] = time.Now()
	rc.evict()
	return true
}

func (rc *ReplayCache) evict() {
	now := time.Now()
	for k, t := range rc.entries {
		if now.Sub(t) > rc.window {
			delete(rc.entries, k)
		}
	}
}

// TranscriptHasher accumulates raw handshake bytes for transcript hash computation.
type TranscriptHasher struct {
	h        hash.Hash
	clientHello []byte
	serverHello []byte
	state    int // 0: waiting for ClientHello, 1: waiting for ServerHello, 2: done
}

func NewTranscriptHasher() *TranscriptHasher {
	return &TranscriptHasher{
		h:     sha256.New(),
		state: 0,
	}
}

// FeedClientHello records the raw ClientHello bytes (full TLS record including header).
func (t *TranscriptHasher) FeedClientHello(raw []byte) {
	if t.state == 0 {
		t.clientHello = make([]byte, len(raw))
		copy(t.clientHello, raw)
		t.state = 1
	}
}

// FeedServerHello records the raw ServerHello bytes (full TLS record including header).
func (t *TranscriptHasher) FeedServerHello(raw []byte) {
	if t.state == 1 {
		t.serverHello = make([]byte, len(raw))
		copy(t.serverHello, raw)
		t.state = 2
	}
}

// Sum returns the transcript hash after both ClientHello and ServerHello have been fed.
func (t *TranscriptHasher) Sum() ([]byte, error) {
	if t.state < 2 {
		return nil, fmt.Errorf("transcript incomplete: state=%d", t.state)
	}
	t.h.Reset()
	t.h.Write(t.clientHello)
	t.h.Write(t.serverHello)
	return t.h.Sum(nil), nil
}
