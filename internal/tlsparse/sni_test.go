package tlsparse

import (
	"testing"
)

func TestExtractSNI(t *testing.T) {
	// Minimal ClientHello with SNI extension for "example.com"
	// This is a synthetic test vector.
	ch := buildTestClientHello("example.com")

	sni, err := ExtractSNI(ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sni != "example.com" {
		t.Errorf("expected 'example.com', got '%s'", sni)
	}
}

func TestExtractSNINoExtension(t *testing.T) {
	// ClientHello without extensions - must have proper 32-byte random
	random := make([]byte, 32)
	ch := []byte{
		0x01,                   // handshake type: ClientHello
		0x00, 0x00, 0x2b,       // length
		0x03, 0x03,             // version: TLS 1.2
	}
	ch = append(ch, random...)
	ch = append(ch,
		0x00, // session id length: 0
		0x00, 0x02, // cipher suites length: 2
		0x00, 0x2f, // TLS_RSA_WITH_AES_128_CBC_SHA
		0x01, // compression methods length: 1
		0x00, // no compression
		0x00, 0x00, // extensions length: 0
	)

	_, err := ExtractSNI(ch)
	if err != ErrNoSNI {
		t.Errorf("expected ErrNoSNI, got %v", err)
	}
}

func TestExtractSNIMalformed(t *testing.T) {
	_, err := ExtractSNI([]byte{0x01, 0x00})
	if err != ErrMalformedClientHello {
		t.Errorf("expected ErrMalformedClientHello, got %v", err)
	}
}

func TestExtractSNIWrongType(t *testing.T) {
	ch := []byte{0x02, 0x00, 0x00, 0x00, 0x00, 0x00}
	_, err := ExtractSNI(ch)
	if err != ErrNotClientHello {
		t.Errorf("expected ErrNotClientHello, got %v", err)
	}
}

// buildTestClientHello constructs a minimal ClientHello with an SNI extension.
func buildTestClientHello(hostname string) []byte {
	hostBytes := []byte(hostname)

	// SNI extension
	sniEntry := []byte{
		0x00,                   // name type: hostname
		byte(len(hostBytes) >> 8), byte(len(hostBytes)), // name length
	}
	sniEntry = append(sniEntry, hostBytes...)

	sniList := []byte{
		byte(len(sniEntry)>>8) & 0xff, byte(len(sniEntry)) & 0xff, // list length
	}
	sniList = append(sniList, sniEntry...)

	sniExt := []byte{
		0x00, 0x00, // extension type: SNI
		byte(len(sniList)>>8) & 0xff, byte(len(sniList)) & 0xff, // extension length
	}
	sniExt = append(sniExt, sniList...)

	extensionsLen := len(sniExt)
	extensionsField := []byte{
		byte(extensionsLen >> 8), byte(extensionsLen),
	}
	extensionsField = append(extensionsField, sniExt...)

	// ClientHello body
	body := []byte{
		0x03, 0x03, // version TLS 1.2
	}
	body = append(body, make([]byte, 32)...) // random
	body = append(body, 0x00)                // session id length
	body = append(body, 0x00, 0x02)          // cipher suites length
	body = append(body, 0x00, 0x2f)          // one cipher suite
	body = append(body, 0x01, 0x00)          // compression methods
	body = append(body, extensionsField...)

	// Handshake header
	handshakeLen := len(body)
	msg := []byte{
		0x01, // type: ClientHello
		byte(handshakeLen >> 16), byte(handshakeLen >> 8), byte(handshakeLen),
	}
	msg = append(msg, body...)

	return msg
}
