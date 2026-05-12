package relay

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/chimney-project/chimney/internal/auth"
	"github.com/chimney-project/chimney/internal/config"
	"github.com/chimney-project/chimney/internal/mimicry"
	"github.com/chimney-project/chimney/internal/tlsparse"
	"github.com/chimney-project/chimney/internal/transport"
)

type Relay struct {
	cfg       *config.Config
	listener  net.Listener
	connWg    sync.WaitGroup
	replay    *auth.ReplayCache
	padding   *mimicry.PaddingEngine
	timing    *mimicry.TimingModel
}

func New(cfg *config.Config) (*Relay, error) {
	return &Relay{
		cfg:     cfg,
		replay:  auth.NewReplayCache(cfg.Auth.ReplayWindow),
		padding: mimicry.NewPaddingEngine(),
		timing:  mimicry.NewTimingModel(100 * time.Millisecond),
	}, nil
}

func (r *Relay) Run(ctx context.Context) error {
	var err error
	r.listener, err = net.Listen("tcp", r.cfg.Relay.ListenAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", r.cfg.Relay.ListenAddr, err)
	}
	defer r.listener.Close()

	go func() {
		<-ctx.Done()
		r.listener.Close()
	}()

	for {
		conn, err := r.listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				r.connWg.Wait()
				return ctx.Err()
			default:
				continue
			}
		}

		r.connWg.Add(1)
		go func() {
			defer r.connWg.Done()
			r.handleConn(ctx, conn)
		}()
	}
}

func (r *Relay) handleConn(ctx context.Context, clientConn net.Conn) {
	conn, err := r.HandleConn(ctx, clientConn)
	if err != nil {
		return
	}
	// In passthrough mode HandleConn handles everything internally.
	// In covert mode it returns the covert net.Conn for the caller to use.
	_ = conn
}

// HandleConn processes a single client connection through the Chimney relay pipeline.
// It reads the TLS ClientHello, selects an origin via SNI, forwards the handshake,
// then inspects the first Application Data record for AuthFrame.
//
// If authentication succeeds (covert mode), it returns the covert net.Conn for the caller.
// If authentication fails (passthrough mode), it splices bidirectionally and returns nil.
// The caller is responsible for closing the returned connection.
func (r *Relay) HandleConn(ctx context.Context, clientConn net.Conn) (net.Conn, error) {
	detector := tlsparse.NewHandshakeDetector()
	hasher := auth.NewTranscriptHasher()
	hbuf := newHandshakeBuffer()

	// Phase 1: Read ClientHello and determine origin
	header, headerBytes, err := tlsparse.PeekRecordHeader(clientConn)
	if err != nil {
		clientConn.Close()
		return nil, fmt.Errorf("peek record header: %w", err)
	}

	if header.ContentType != tlsparse.ContentTypeHandshake {
		clientConn.Close()
		return nil, fmt.Errorf("expected handshake record, got content type %d", header.ContentType)
	}

	firstRecord := make([]byte, int(header.Length))
	if _, err := io.ReadFull(clientConn, firstRecord); err != nil {
		clientConn.Close()
		return nil, fmt.Errorf("read first record: %w", err)
	}
	fullFirstRecord := append(headerBytes, firstRecord...)

	sni, _ := tlsparse.ExtractSNI(firstRecord)
	originAddr := r.resolveOrigin(sni)

	originConn, err := net.DialTimeout("tcp", originAddr, 10*time.Second)
	if err != nil {
		clientConn.Close()
		return nil, fmt.Errorf("dial origin %s: %w", originAddr, err)
	}

	if _, err := originConn.Write(fullFirstRecord); err != nil {
		clientConn.Close()
		originConn.Close()
		return nil, fmt.Errorf("forward first record: %w", err)
	}

	hasher.FeedClientHello(fullFirstRecord)
	hbuf.write(fullFirstRecord)
	detector.Feed(header)

	// Phase 2: Forward remaining handshake records bidirectionally
	r.relayHandshake(ctx, clientConn, originConn, detector, hasher, hbuf)

	if !detector.IsComplete() {
		clientConn.Close()
		originConn.Close()
		return nil, fmt.Errorf("handshake did not complete")
	}

	// Phase 3: Inspect first Application Data record for AuthFrame
	session := transport.NewSessionState()
	return r.routeSession(ctx, clientConn, originConn, hasher, session)
}

func (r *Relay) resolveOrigin(sni string) string {
	if sni != "" {
		if addr, ok := r.cfg.Origin.SNIMap[sni]; ok {
			return addr
		}
	}
	return r.cfg.Origin.Default
}

func (r *Relay) relayHandshake(ctx context.Context, client, origin net.Conn, detector *tlsparse.HandshakeDetector, hasher *auth.TranscriptHasher, hbuf *handshakeBuffer) {
	// Buffer to read from both directions
	// Client -> Origin: forward and observe
	// Origin -> Client: forward and observe (track ServerHello)
	done := make(chan struct{})
	go func() {
		r.forwardClientHandshake(client, origin, detector, hasher, hbuf)
		close(done)
	}()

	r.forwardOriginHandshake(origin, client, detector, hasher, hbuf)
	<-done
}

func (r *Relay) forwardClientHandshake(client, origin net.Conn, detector *tlsparse.HandshakeDetector, hasher *auth.TranscriptHasher, hbuf *handshakeBuffer) {
	for {
		header, headerBytes, err := tlsparse.PeekRecordHeader(client)
		if err != nil {
			return
		}

		payload := make([]byte, int(header.Length))
		if _, err := io.ReadFull(client, payload); err != nil {
			return
		}

		fullRecord := append(headerBytes, payload...)
		if _, err := origin.Write(fullRecord); err != nil {
			return
		}

		hbuf.write(fullRecord)
		if !detector.Feed(header) {
			return
		}
	}
}

func (r *Relay) forwardOriginHandshake(origin, client net.Conn, detector *tlsparse.HandshakeDetector, hasher *auth.TranscriptHasher, hbuf *handshakeBuffer) {
	firstServerRecord := true
	for {
		header, headerBytes, err := tlsparse.PeekRecordHeader(origin)
		if err != nil {
			return
		}

		payload := make([]byte, int(header.Length))
		if _, err := io.ReadFull(origin, payload); err != nil {
			return
		}

		fullRecord := append(headerBytes, payload...)
		if _, err := client.Write(fullRecord); err != nil {
			return
		}

		// Feed the first server handshake record as ServerHello
		if firstServerRecord && header.ContentType == tlsparse.ContentTypeHandshake {
			hasher.FeedServerHello(fullRecord)
			firstServerRecord = false
		}

		hbuf.write(fullRecord)
		if !detector.Feed(header) {
			return
		}
	}
}

// routeSession inspects the first Application Data record for AuthFrame and
// returns the appropriate connection. On covert auth success, returns the
// client net.Conn for the caller to use as a covert tunnel. On passthrough,
// it splices bidirectionally and returns nil.
func (r *Relay) routeSession(ctx context.Context, client, origin net.Conn, hasher *auth.TranscriptHasher, session *transport.SessionState) (net.Conn, error) {
	// Read the first Application Data record from client
	header, headerBytes, err := tlsparse.PeekRecordHeader(client)
	if err != nil {
		spliceBidirectional(ctx, client, origin)
		return nil, nil
	}

	payload := make([]byte, int(header.Length))
	if _, err := io.ReadFull(client, payload); err != nil {
		spliceBidirectional(ctx, client, origin)
		return nil, nil
	}

	// Try to parse as AuthFrame
	transcriptHash, err := hasher.Sum()
	if err != nil {
		origin.Write(append(headerBytes, payload...))
		spliceBidirectional(ctx, client, origin)
		return nil, nil
	}

	frame, frameErr := auth.Deserialize(payload)
	if frameErr == nil {
		now := time.Now().Unix()
		diff := now - frame.Timestamp
		if diff < 0 {
			diff = -diff
		}
		if diff > int64(r.cfg.Auth.ReplayWindow.Seconds()) {
			goto passthrough
		}

		if auth.VerifyAuthTag(transcriptHash, []byte(r.cfg.Auth.SharedKey), frame.AuthTag) {
			if r.replay.CheckAndStore(frame.AuthTag) {
				session.TransitionToCovert()
				// Start covert tunnel — origin side runs in background
				go r.relayCovertTunnel(ctx, client, origin)
				// Return client conn for caller to use as covert tunnel
				return client, nil
			}
		}
	}

passthrough:
	session.StayPassthrough()
	origin.Write(append(headerBytes, payload...))
	spliceBidirectional(ctx, client, origin)
	return nil, nil
}

// relayCovertTunnel handles the authenticated covert data path.
// Client sends covert frames embedded in TLS Application Data records.
// The relay extracts covert payloads and forwards them to origin as raw data,
// and vice versa. Cover traffic (padding) is injected to maintain traffic shape.
func (r *Relay) relayCovertTunnel(ctx context.Context, client, origin net.Conn) {
	done := make(chan struct{})

	// Client -> Origin: extract covert data from framed TLS records
	go func() {
		defer func() { close(done) }()
		r.relayCovertClientToOrigin(ctx, client, origin)
	}()

	// Origin -> Client: wrap origin responses as covert frames in TLS records
	r.relayCovertOriginToClient(ctx, origin, client)
}

func (r *Relay) relayCovertClientToOrigin(ctx context.Context, client, origin net.Conn) {
	for {
		// Read TLS record header
		header, _, err := tlsparse.PeekRecordHeader(client)
		if err != nil {
			return
		}

		if header.ContentType != tlsparse.ContentTypeApplicationData {
			// Non-application data: skip
			skip := make([]byte, int(header.Length))
			if _, err := io.ReadFull(client, skip); err != nil {
				return
			}
			continue
		}

		// Read the TLS record payload
		payload := make([]byte, int(header.Length))
		if _, err := io.ReadFull(client, payload); err != nil {
			return
		}

		// Deserialize covert frame
		frame, err := transport.DeserializeFrame(bytes.NewReader(payload))
		if err != nil {
			return
		}

		switch frame.Type {
		case transport.FrameTypeData:
			// Apply timing model pacing
			if delay := r.timing.PacingDelay(); delay > 0 {
				time.Sleep(delay)
			}
			// Forward actual data to origin
			if len(frame.Payload) > 0 {
				if _, err := origin.Write(frame.Payload); err != nil {
					return
				}
			}
		case transport.FrameTypePadding:
			// Discard padding frames
		case transport.FrameTypeClose:
			return
		}
	}
}

func (r *Relay) relayCovertOriginToClient(ctx context.Context, origin, client net.Conn) {
	buf := make([]byte, 16384)
	for {
		// Apply burst interval timing
		if delay := r.timing.BurstInterval(); delay > 0 {
			time.Sleep(delay)
		}

		n, err := origin.Read(buf)
		if err != nil {
			// Send close frame
			closeFrame := &transport.CovertFrame{Type: transport.FrameTypeClose}
			if data, err := closeFrame.Serialize(); err == nil {
				client.Write(data)
			}
			return
		}

		// Wrap origin data as a covert data frame
		frame := &transport.CovertFrame{
			Type:    transport.FrameTypeData,
			Payload: buf[:n],
		}
		data, err := frame.Serialize()
		if err != nil {
			return
		}

		// Pad to look like a typical TLS record
		padded := r.padding.Pad(data, 64)

		if _, err := client.Write(padded); err != nil {
			return
		}

		// Periodically inject padding-only frames for cover traffic
		if r.timing.ThinkTime() > 800*time.Millisecond {
			padFrame := &transport.CovertFrame{
				Type:    transport.FrameTypePadding,
				Payload: make([]byte, 32),
			}
			if padData, err := padFrame.Serialize(); err == nil {
				paddedPad := r.padding.Pad(padData, 64)
				client.Write(paddedPad)
			}
		}
	}
}

func spliceBidirectional(ctx context.Context, c1, c2 net.Conn) {
	done := make(chan struct{})

	go func() {
		io.Copy(c1, c2)
		c1.Close()
	}()

	go func() {
		io.Copy(c2, c1)
		c2.Close()
	}()

	<-done
}

// handshakeBuffer accumulates raw handshake bytes for debugging/auditing.
type handshakeBuffer struct {
	mu   sync.Mutex
	data []byte
}

func newHandshakeBuffer() *handshakeBuffer {
	return &handshakeBuffer{}
}

func (b *handshakeBuffer) write(data []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data = append(b.data, data...)
}
