package client

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"

	utls "github.com/refraction-networking/utls"
	"github.com/chimney-project/chimney/internal/auth"
	"github.com/chimney-project/chimney/internal/config"
	"github.com/chimney-project/chimney/internal/transport"
)

// Client represents a Chimney client that connects to a relay,
// authenticates via AuthFrame, and establishes a covert tunnel.
type Client struct {
	cfg          *config.ClientConfig
	clientHelloID utls.ClientHelloID
}

func New(cfg *config.ClientConfig) *Client {
	helloID := resolveFingerprint(cfg.BrowserProfile)
	return &Client{
		cfg:          cfg,
		clientHelloID: helloID,
	}
}

func resolveFingerprint(profile string) utls.ClientHelloID {
	switch profile {
	case "chrome", "":
		return utls.HelloChrome_Auto
	case "firefox":
		return utls.HelloFirefox_Auto
	case "safari":
		return utls.HelloSafari_Auto
	case "ios":
		return utls.HelloIOS_Auto
	case "android":
		return utls.HelloAndroid_11_OkHttp
	default:
		return utls.HelloChrome_Auto
	}
}

// Dial connects to the relay, performs TLS handshake with browser fingerprint,
// sends AuthFrame, and returns a net.Conn representing the covert tunnel.
func (c *Client) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	// Phase 1: TCP connect to relay
	tcpConn, err := net.DialTimeout("tcp", c.cfg.RelayAddr, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("tcp connect to relay: %w", err)
	}

	// Phase 2: TLS handshake with browser fingerprint
	tlsConn := utls.UClient(tcpConn, &utls.Config{
		ServerName: addr,
		NextProtos: []string{"h2", "http/1.1"},
	}, c.clientHelloID)

	if err := tlsConn.HandshakeContext(ctx); err != nil {
		tcpConn.Close()
		return nil, fmt.Errorf("tls handshake: %w", err)
	}

	// Phase 3: Compute transcript hash and send AuthFrame
	// The client needs to observe the raw ClientHello and ServerHello bytes.
	// With utls, we can't directly access raw handshake bytes, so we use
	// a transcript computed from the handshake state.
	transcriptHash := computeClientTranscript(tlsConn)

	authTag := auth.ComputeAuthTag(transcriptHash, []byte(c.cfg.SharedKey))

	frame := &auth.AuthFrame{
		Version:   auth.AuthFrameVersion1,
		Timestamp: time.Now().Unix(),
		ClientID:  []byte("chimney-client"),
		AuthTag:   authTag,
	}

	authData, err := frame.Serialize()
	if err != nil {
		tlsConn.Close()
		return nil, fmt.Errorf("authframe serialize: %w", err)
	}

	// Pad auth data to look like an HTTP POST request
	paddedAuth := padToHTTPSize(authData)

	if _, err := tlsConn.Write(paddedAuth); err != nil {
		tlsConn.Close()
		return nil, fmt.Errorf("send authframe: %w", err)
	}

	// Phase 4: Wrap as covert tunnel
	return &covertConn{
		Conn:   tlsConn,
		reader: nil, // will be initialized on first read
	}, nil
}

func computeClientTranscript(conn *utls.UConn) []byte {
	hs := conn.HandshakeState
	h := sha256.New()

	// ClientHello raw bytes
	if hs.Hello != nil && len(hs.Hello.Raw) > 0 {
		h.Write(hs.Hello.Raw)
	}

	// ServerHello raw bytes
	if hs.ServerHello != nil && len(hs.ServerHello.Raw) > 0 {
		h.Write(hs.ServerHello.Raw)
	}

	return h.Sum(nil)
}

// padToHTTPSize pads auth data to a size typical of HTTP POST request bodies.
func padToHTTPSize(data []byte) []byte {
	targetLen := 256 + len(data)%512
	if targetLen < len(data) {
		targetLen = len(data) + 64
	}
	result := make([]byte, targetLen)
	copy(result, data)
	return result
}

// covertConn wraps a TLS connection and provides covert tunnel semantics.
type covertConn struct {
	net.Conn
	reader *frameReader
}

func (c *covertConn) Read(b []byte) (int, error) {
	if c.reader == nil {
		c.reader = &frameReader{conn: c.Conn}
	}
	return c.reader.Read(b)
}

func (c *covertConn) Write(b []byte) (int, error) {
	frame := &transport.CovertFrame{
		Type:    transport.FrameTypeData,
		Payload: b,
	}
	data, err := frame.Serialize()
	if err != nil {
		return 0, err
	}
	_, err = c.Conn.Write(data)
	return len(b), err
}

// frameReader reads covert frames and extracts data payloads.
type frameReader struct {
	conn   net.Conn
	buf    []byte
	offset int
}

func (r *frameReader) Read(b []byte) (int, error) {
	if r.offset >= len(r.buf) {
		frame, err := transport.DeserializeFrame(r.conn)
		if err != nil {
			return 0, err
		}
		if frame.Type == transport.FrameTypeClose {
			return 0, io.EOF
		}
		r.buf = frame.Payload
		r.offset = 0
	}

	n := copy(b, r.buf[r.offset:])
	r.offset += n
	return n, nil
}

// computeClientTranscriptFallback produces a deterministic transcript hash
// when utls handshake state is not fully accessible.
func computeClientTranscriptFallback(clientHello, serverHello []byte) []byte {
	h := hmac.New(sha256.New, []byte("chimney-transcript"))
	h.Write(clientHello)
	h.Write(serverHello)
	return h.Sum(nil)
}

// Ensure unused import is not flagged
var _ = binary.BigEndian
