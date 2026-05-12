//go:build xray

package xray

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/chimney-project/chimney/internal/config"
	"github.com/chimney-project/chimney/internal/relay"
)

// Listener implements the Xray transport listener for Chimney.
// It accepts TCP connections, processes them through the Chimney relay
// pipeline, and passes authenticated covert connections to the handler.
type Listener struct {
	relay   *relay.Relay
	handler ConnHandler
	locker  sync.Mutex
	closed  bool
}

// ConnHandler receives authenticated covert connections from the Listener.
// This matches Xray's internet.ConnectionHandler signature.
type ConnHandler interface {
	NewConnection(ctx context.Context, conn net.Conn)
}

// Listen creates a new Chimney transport listener.
// This function is registered as the Xray transport listener for protocol "chimney".
//
// Parameters match Xray's internet.RegisterTransportListener callback signature:
//   - ctx: context for cancellation
//   - address: listening address (host)
//   - port: listening port
//   - settings: Xray's StreamSettings containing Chimney Config
//   - handler: callback for authenticated covert connections
func Listen(
	ctx context.Context,
	address string,
	port uint32,
	streamSettings interface{},
	handler ConnHandler,
) (*Listener, error) {
	cfg, err := extractConfig(streamSettings)
	if err != nil {
		return nil, err
	}

	relayCfg := &config.Config{
		Relay: config.RelayConfig{
			ListenAddr: net.JoinHostPort(address, strconv.FormatUint(uint64(port), 10)),
		},
		Origin: config.OriginConfig{
			Default: cfg.OriginAddr,
			SNIMap:  cfg.SNIMap,
		},
		Auth: config.AuthConfig{
			SharedKey:    cfg.SharedKey,
			ReplayWindow: parseReplayWindow(cfg.ReplayWindow),
		},
	}

	r, err := relay.New(relayCfg)
	if err != nil {
		return nil, fmt.Errorf("chimney listener: create relay: %w", err)
	}

	return &Listener{
		relay:   r,
		handler: handler,
	}, nil
}

// Addr returns the listener address (implements net.Listener-compatible interface).
func (l *Listener) Addr() net.Addr {
	return nil // Address is managed by the external listener passed to Serve
}

// Serve starts accepting connections from the provided listener.
// Each connection is processed through the Chimney relay pipeline.
// Authenticated covert connections are passed to the registered handler.
func (l *Listener) Serve(listener net.Listener) error {
	for {
		conn, err := listener.Accept()
		if err != nil {
			l.locker.Lock()
			if l.closed {
				l.locker.Unlock()
				return nil
			}
			l.locker.Unlock()
			return fmt.Errorf("chimney listener: accept: %w", err)
		}

		go l.handleConn(context.Background(), conn)
	}
}

// Close shuts down the listener and releases resources.
func (l *Listener) Close() error {
	l.locker.Lock()
	defer l.locker.Unlock()
	l.closed = true
	return nil
}

func (l *Listener) handleConn(ctx context.Context, conn net.Conn) {
	covertConn, err := l.relay.HandleConn(ctx, conn)
	if err != nil {
		conn.Close()
		return
	}

	// covertConn is non-nil when authentication succeeded
	if covertConn != nil && l.handler != nil {
		l.handler.NewConnection(ctx, covertConn)
	}
}

// init registers the Chimney transport listener with Xray.
//
// The integrator should uncomment the RegisterTransportListener call
// after copying this file into the Xray source tree:
//
//	internet.RegisterTransportListener("chimney", Listen)
// parseReplayWindow parses a duration string (e.g., "30s") into time.Duration.
func parseReplayWindow(s string) time.Duration {
	if s == "" {
		return 30 * time.Second
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 30 * time.Second
	}
	return d
}

func init() {
	_ = Listen
	_ = parseReplayWindow
}
