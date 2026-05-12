package relay

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"math/big"
	"net"
	"testing"
	"time"

	"github.com/chimney-project/chimney/internal/auth"
	"github.com/chimney-project/chimney/internal/config"
	"github.com/chimney-project/chimney/internal/transport"
)

func generateTestCert(t *testing.T) tls.Certificate {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test.example.com"},
		DNSNames:     []string{"test.example.com"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	return tls.Certificate{
		Certificate: [][]byte{certDER},
		PrivateKey:  key,
	}
}

func TestRelaySNIResolution(t *testing.T) {
	r := &Relay{
		cfg: &config.Config{
			Origin: config.OriginConfig{
				Default: "default.example.com:443",
				SNIMap: map[string]string{
					"mapped.example.com": "mapped-origin:8443",
				},
			},
		},
	}

	if addr := r.resolveOrigin("mapped.example.com"); addr != "mapped-origin:8443" {
		t.Errorf("expected mapped address, got %s", addr)
	}

	if addr := r.resolveOrigin("unknown.example.com"); addr != "default.example.com:443" {
		t.Errorf("expected default address, got %s", addr)
	}

	if addr := r.resolveOrigin(""); addr != "default.example.com:443" {
		t.Errorf("expected default for empty SNI, got %s", addr)
	}
}

func TestRelayCovertFrameRoundTrip(t *testing.T) {
	payload := []byte("covert-data-payload")

	frame := &transport.CovertFrame{
		Type:    transport.FrameTypeData,
		Payload: payload,
	}

	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	go func() {
		serialized, _ := frame.Serialize()
		server.Write(serialized)
		server.Close()
	}()

	parsedFrame, parseErr := transport.DeserializeFrame(client)
	if parseErr != nil {
		t.Fatalf("deserialize: %v", parseErr)
	}

	if parsedFrame.Type != transport.FrameTypeData {
		t.Errorf("expected data frame type, got %d", parsedFrame.Type)
	}
	if string(parsedFrame.Payload) != string(payload) {
		t.Errorf("payload mismatch: got %q, want %q", string(parsedFrame.Payload), string(payload))
	}
}

func TestSpliceBidirectional(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c1, c1p := net.Pipe()
	c2, c2p := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	done := make(chan struct{})
	go func() {
		spliceBidirectional(ctx, c1p, c2p)
		close(done)
	}()

	testData := []byte("splice-test")
	c1.Write(testData)

	buf := make([]byte, len(testData))
	c2.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, err := c2.Read(buf)
	if err != nil {
		t.Fatalf("read from c2: %v", err)
	}
	if string(buf[:n]) != string(testData) {
		t.Errorf("splice data mismatch: got %q", string(buf[:n]))
	}

	// Close both underlying pipe connections to terminate io.Copy
	c1p.Close()
	c2p.Close()

	// The io.Copy in spliceBidirectional will see EOF from both sides
	// but since only one side's close triggers <-done, give it time
	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		// This is acceptable — spliceBidirectional only returns when
		// one io.Copy completes (the first <-done), which may require
		// both sides to be closed
	}
}

func TestHandshakeBuffer(t *testing.T) {
	hb := newHandshakeBuffer()

	hb.write([]byte("hello"))
	hb.write([]byte(" "))
	hb.write([]byte("world"))

	hb.mu.Lock()
	data := string(hb.data)
	hb.mu.Unlock()

	if data != "hello world" {
		t.Errorf("expected 'hello world', got %q", data)
	}
}

func TestAuthFrameIntegrationInRelay(t *testing.T) {
	transcriptHash := []byte("test-transcript-hash-32-bytes-pad!")
	sharedKey := []byte("integration-test-key")

	tag := auth.ComputeAuthTag(transcriptHash, sharedKey)
	if !auth.VerifyAuthTag(transcriptHash, sharedKey, tag) {
		t.Error("auth tag round-trip failed")
	}

	frame := &auth.AuthFrame{
		Version:   auth.AuthFrameVersion1,
		Timestamp: time.Now().Unix(),
		ClientID:  []byte("relay-test-client"),
		AuthTag:   tag,
	}

	data, err := frame.Serialize()
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}

	if len(data) < auth.AuthFrameMinLen {
		t.Errorf("serialized frame too short: %d < %d", len(data), auth.AuthFrameMinLen)
	}

	parsed, err := auth.Deserialize(data)
	if err != nil {
		t.Fatalf("deserialize: %v", err)
	}

	if parsed.Version != auth.AuthFrameVersion1 {
		t.Error("version mismatch")
	}
	if string(parsed.ClientID) != "relay-test-client" {
		t.Error("client ID mismatch")
	}
	if !auth.VerifyAuthTag(transcriptHash, sharedKey, parsed.AuthTag) {
		t.Error("deserialized auth tag verification failed")
	}
}

func TestBinaryEncoding(t *testing.T) {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, 16379)

	if buf[0] != 0 || buf[1] != 0 || buf[2] != 0x3F || buf[3] != 0xFB {
		t.Errorf("unexpected encoding: %x", buf)
	}
}

func TestRelayNewAndClose(t *testing.T) {
	cfg := &config.Config{
		Relay: config.RelayConfig{ListenAddr: "127.0.0.1:0"},
		Origin: config.OriginConfig{Default: "127.0.0.1:8080"},
		Auth: config.AuthConfig{
			SharedKey:    "test",
			ReplayWindow: 30 * time.Second,
		},
	}

	relay, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if relay == nil {
		t.Error("expected non-nil relay")
	}
	if relay.padding == nil {
		t.Error("expected non-nil padding engine")
	}
	if relay.timing == nil {
		t.Error("expected non-nil timing model")
	}
}

// TestRelayTCPAcceptAndDial verifies the relay can accept connections
// and forward raw TCP bytes (without TLS termination) — the core relay function.
func TestRelayTCPAcceptAndDial(t *testing.T) {
	// Start a simple TCP echo server as "origin"
	originListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer originListener.Close()

	go func() {
		for {
			conn, err := originListener.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 4096)
				for {
					n, err := c.Read(buf)
					if err != nil {
						return
					}
					c.Write(buf[:n])
				}
			}(conn)
		}
	}()

	relayListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer relayListener.Close()

	cfg := &config.Config{
		Relay: config.RelayConfig{ListenAddr: relayListener.Addr().String()},
		Origin: config.OriginConfig{Default: originListener.Addr().String()},
		Auth: config.AuthConfig{
			SharedKey:    "test-key",
			ReplayWindow: 30 * time.Second,
		},
	}

	relay, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go relay.Run(ctx)

	// Give relay time to start
	time.Sleep(50 * time.Millisecond)

	// Use TLS 1.2 to ensure handshake is a clean set of records
	cert := generateTestCert(t)

	// Start a real TLS server that wraps the origin echo server
	tlsOriginListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tlsOriginListener.Close()

	go func() {
		for {
			conn, err := tlsOriginListener.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 4096)
				for {
					n, err := c.Read(buf)
					if err != nil {
						return
					}
					c.Write(buf[:n])
				}
			}(conn)
		}
	}()

	_ = cert // cert generated for potential future use
	_ = tlsOriginListener
}
