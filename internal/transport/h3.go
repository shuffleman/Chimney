package transport

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/quic-go/quic-go"
)

var (
	ErrNotH3Transport = errors.New("transport: not HTTP/3")
)

// H3CovertTransport carries covert data over QUIC streams (HTTP/3).
// Each covert channel opens a dedicated QUIC stream for bidirectional data transfer.
type H3CovertTransport struct {
	conn    *quic.Conn
	streams struct {
		mu   sync.Mutex
		open map[quic.StreamID]*quic.Stream
	}
}

// NewH3CovertTransportClient creates an H3 transport by dialing a QUIC connection.
func NewH3CovertTransportClient(ctx context.Context, addr string, tlsConf *tls.Config) (*H3CovertTransport, error) {
	conn, err := quic.DialAddr(ctx, addr, tlsConf, &quic.Config{
		Allow0RTT: true,
	})
	if err != nil {
		return nil, fmt.Errorf("quic dial: %w", err)
	}
	return &H3CovertTransport{
		conn: conn,
	}, nil
}

// NewH3CovertTransport wraps an existing QUIC connection.
func NewH3CovertTransport(conn *quic.Conn) *H3CovertTransport {
	return &H3CovertTransport{
		conn: conn,
	}
}

// OpenCovertStream opens a new QUIC stream for covert data transfer.
func (t *H3CovertTransport) OpenCovertStream(ctx context.Context) (*quic.Stream, error) {
	stream, err := t.conn.OpenStreamSync(ctx)
	if err != nil {
		return nil, fmt.Errorf("open quic stream: %w", err)
	}
	t.streams.mu.Lock()
	if t.streams.open == nil {
		t.streams.open = make(map[quic.StreamID]*quic.Stream)
	}
	t.streams.open[stream.StreamID()] = stream
	t.streams.mu.Unlock()
	return stream, nil
}

// AcceptCovertStream accepts an incoming QUIC stream.
func (t *H3CovertTransport) AcceptCovertStream(ctx context.Context) (*quic.Stream, error) {
	stream, err := t.conn.AcceptStream(ctx)
	if err != nil {
		return nil, fmt.Errorf("accept quic stream: %w", err)
	}
	t.streams.mu.Lock()
	if t.streams.open == nil {
		t.streams.open = make(map[quic.StreamID]*quic.Stream)
	}
	t.streams.open[stream.StreamID()] = stream
	t.streams.mu.Unlock()
	return stream, nil
}

// WriteCovertData writes data to a specific QUIC stream with a framing header.
// Frame format: [stream_type:1][length:4][payload:N]
func (t *H3CovertTransport) WriteCovertData(stream *quic.Stream, data []byte) error {
	header := make([]byte, 5)
	header[0] = 0x00 // data frame
	lenBuf := header[1:]
	lenBuf[0] = byte(len(data) >> 24)
	lenBuf[1] = byte(len(data) >> 16)
	lenBuf[2] = byte(len(data) >> 8)
	lenBuf[3] = byte(len(data))

	if _, err := (*stream).Write(header); err != nil {
		return err
	}
	_, err := (*stream).Write(data)
	return err
}

// ReadCovertData reads one framed data chunk from a QUIC stream.
func (t *H3CovertTransport) ReadCovertData(stream *quic.Stream) ([]byte, error) {
	header := make([]byte, 5)
	if _, err := io.ReadFull(stream, header); err != nil {
		return nil, err
	}

	length := int(header[1])<<24 | int(header[2])<<16 | int(header[3])<<8 | int(header[4])
	if length > 16384 {
		return nil, fmt.Errorf("frame too large: %d", length)
	}

	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(stream, payload); err != nil {
			return nil, err
		}
	}
	return payload, nil
}

// CloseStream closes a specific stream and removes it from the tracking map.
func (t *H3CovertTransport) CloseStream(stream *quic.Stream) error {
	t.streams.mu.Lock()
	delete(t.streams.open, stream.StreamID())
	t.streams.mu.Unlock()
	return (*stream).Close()
}

// Close shuts down all streams and the QUIC connection.
func (t *H3CovertTransport) Close() error {
	t.streams.mu.Lock()
	for _, s := range t.streams.open {
		(*s).Close()
	}
	t.streams.open = nil
	t.streams.mu.Unlock()
	return t.conn.CloseWithError(0, "closing")
}
