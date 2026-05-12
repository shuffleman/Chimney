package transport

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"

	"golang.org/x/net/http2"
)

const (
	// H2CovertStreamID is the stream ID used for covert data.
	// Client-initiated streams use odd numbers starting from 1.
	H2CovertStreamID uint32 = 1

	// H2CoverStreamID is used for cover traffic.
	H2CoverStreamID uint32 = 3
)

var (
	ErrNotH2Transport = errors.New("transport: not HTTP/2")
)

// H2CovertTransport carries covert data over HTTP/2 frames.
// It uses the http2.Framer to write/read valid H2 frames,
// embedding covert payloads in DATA frames on specific stream IDs.
type H2CovertTransport struct {
	framer  *http2.Framer
	conn    net.Conn
	mu      sync.Mutex
	bufPool sync.Pool
}

func NewH2CovertTransport(conn net.Conn) *H2CovertTransport {
	t := &H2CovertTransport{
		conn: conn,
		bufPool: sync.Pool{
			New: func() interface{} { return make([]byte, 0, 4096) },
		},
	}
	t.framer = http2.NewFramer(conn, conn)
	t.framer.AllowIllegalWrites = true
	t.framer.AllowIllegalReads = true
	return t
}

// WriteCovertData sends covert data as an HTTP/2 DATA frame.
func (t *H2CovertTransport) WriteCovertData(data []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.framer.WriteData(H2CovertStreamID, false, data)
}

// ReadCovertData reads the next covert DATA frame from the H2 stream.
func (t *H2CovertTransport) ReadCovertData() ([]byte, error) {
	for {
		frame, err := t.framer.ReadFrame()
		if err != nil {
			return nil, err
		}

		switch f := frame.(type) {
		case *http2.DataFrame:
			if f.FrameHeader.StreamID == H2CovertStreamID {
				return f.Data(), nil
			}
			// Cover traffic or other data frames: discard
		case *http2.HeadersFrame:
			// Headers on our stream: ok, ignore
		case *http2.SettingsFrame:
			// SETTINGS: handle as keepalive
		case *http2.RSTStreamFrame:
			if f.FrameHeader.StreamID == H2CovertStreamID {
				return nil, io.EOF
			}
		case *http2.GoAwayFrame:
			return nil, io.EOF
		}
	}
}

// WriteCoverTraffic sends cover traffic as an HTTP/2 DATA frame on the cover stream.
func (t *H2CovertTransport) WriteCoverTraffic(data []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.framer.WriteData(H2CoverStreamID, false, data)
}

// WriteSettings writes an HTTP/2 SETTINGS frame mimicking a browser profile.
func (t *H2CovertTransport) WriteSettings(settings map[http2.SettingID]uint32) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	var s []http2.Setting
	for id, val := range settings {
		s = append(s, http2.Setting{ID: id, Val: val})
	}
	return t.framer.WriteSettings(s...)
}

// WriteSettingsAck writes a SETTINGS ACK.
func (t *H2CovertTransport) WriteSettingsAck() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.framer.WriteSettingsAck()
}

// WriteWindowUpdate sends a WINDOW_UPDATE frame.
func (t *H2CovertTransport) WriteWindowUpdate(streamID, increment uint32) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.framer.WriteWindowUpdate(streamID, increment)
}

// Close sends a GOAWAY frame and closes the underlying connection.
func (t *H2CovertTransport) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.framer.WriteGoAway(0, http2.ErrCodeNo, nil)
	return t.conn.Close()
}

// ChromeDefaultSettings returns HTTP/2 SETTINGS matching Chrome's defaults.
func ChromeDefaultSettings() map[http2.SettingID]uint32 {
	return map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      65536,
		http2.SettingEnablePush:           0,
		http2.SettingMaxConcurrentStreams: 1000,
		http2.SettingInitialWindowSize:    6291456,
		http2.SettingMaxFrameSize:         16384,
		http2.SettingMaxHeaderListSize:    262144,
	}
}

// FirefoxDefaultSettings returns HTTP/2 SETTINGS matching Firefox's defaults.
func FirefoxDefaultSettings() map[http2.SettingID]uint32 {
	return map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      65536,
		http2.SettingEnablePush:           0,
		http2.SettingMaxConcurrentStreams: 100,
		http2.SettingInitialWindowSize:    12517377,
		http2.SettingMaxFrameSize:         16384,
		http2.SettingMaxHeaderListSize:    262144,
	}
}

// Ensure unused import is not flagged
var _ = binary.BigEndian
var _ = fmt.Sprintf
