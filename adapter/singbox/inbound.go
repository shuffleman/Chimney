//go:build singbox

package singbox

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/chimney-project/chimney/internal/config"
	"github.com/chimney-project/chimney/internal/relay"
)

// Inbound implements the sing-box V2Ray server transport interface for Chimney.
// It wraps Chimney's relay to accept inbound connections and route
// authenticated covert sessions to a handler callback.
//
// Usage in sing-box: registered as a V2Ray transport layer for inbound
// protocols like VLESS, VMess, or Trojan.
type Inbound struct {
	relay   *relay.Relay
	options *TransportOptions
	handler func(ctx context.Context, conn net.Conn)
	access  sync.Mutex
	closed  bool
}

// NewInbound creates a new Chimney inbound transport.
// The options parameter is deserialized from sing-box JSON config.
func NewInbound(options *TransportOptions) (*Inbound, error) {
	if options.SharedKey == "" {
		return nil, fmt.Errorf("chimney inbound: shared_key is required")
	}
	if options.OriginAddr == "" {
		return nil, fmt.Errorf("chimney inbound: origin_addr is required")
	}

	replayWindow := 30 * time.Second
	if options.ReplayWindow != "" {
		if d, err := time.ParseDuration(options.ReplayWindow); err == nil {
			replayWindow = d
		}
	}

	relayCfg := &config.Config{
		Origin: config.OriginConfig{
			Default: options.OriginAddr,
			SNIMap:  options.SNIMap,
		},
		Auth: config.AuthConfig{
			SharedKey:    options.SharedKey,
			ReplayWindow: replayWindow,
		},
	}

	r, err := relay.New(relayCfg)
	if err != nil {
		return nil, fmt.Errorf("chimney inbound: create relay: %w", err)
	}

	return &Inbound{
		relay:   r,
		options: options,
	}, nil
}

// Network returns the supported network types.
func (i *Inbound) Network() []string {
	return []string{"tcp"}
}

// Serve accepts connections from the provided listener and processes them
// through the Chimney relay pipeline. Authenticated covert connections are
// passed to the registered handler.
func (i *Inbound) Serve(listener net.Listener) error {
	for {
		conn, err := listener.Accept()
		if err != nil {
			i.access.Lock()
			closed := i.closed
			i.access.Unlock()
			if closed {
				return nil
			}
			return fmt.Errorf("chimney inbound: accept: %w", err)
		}

		go i.handleConn(context.Background(), conn)
	}
}

// ServePacket is not supported for TCP-based Chimney transport.
func (i *Inbound) ServePacket(packetConn net.PacketConn) error {
	return fmt.Errorf("chimney inbound: packet transport not supported")
}

// Close shuts down the inbound transport and releases resources.
func (i *Inbound) Close() error {
	i.access.Lock()
	defer i.access.Unlock()
	i.closed = true
	return nil
}

// SetHandler registers the connection handler for authenticated covert connections.
func (i *Inbound) SetHandler(handler func(ctx context.Context, conn net.Conn)) {
	i.access.Lock()
	defer i.access.Unlock()
	i.handler = handler
}

func (i *Inbound) handleConn(ctx context.Context, conn net.Conn) {
	covertConn, err := i.relay.HandleConn(ctx, conn)
	if err != nil {
		conn.Close()
		return
	}

	if covertConn != nil {
		i.access.Lock()
		handler := i.handler
		i.access.Unlock()

		if handler != nil {
			handler(ctx, covertConn)
		}
	}
}

// Type returns the transport type identifier.
func (i *Inbound) Type() string {
	return TransportTypeChimney
}
