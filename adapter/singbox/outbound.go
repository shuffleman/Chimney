//go:build singbox

package singbox

import (
	"context"
	"fmt"
	"net"
	"sync"

	"github.com/chimney-project/chimney/internal/client"
	"github.com/chimney-project/chimney/internal/config"
)

// Outbound implements the sing-box V2Ray client transport interface for Chimney.
// It wraps Chimney's client.Client to provide covert tunnel connections
// that appear as normal HTTPS traffic to external observers.
//
// Usage in sing-box: registered as a V2Ray transport layer for outbound
// protocols like VLESS, VMess, or Trojan.
type Outbound struct {
	client  *client.Client
	options *TransportOptions
	addr    string
	port    uint16
	access  sync.Mutex
	closed  bool
}

// NewOutbound creates a new Chimney outbound transport.
// The options parameter is deserialized from sing-box JSON config.
func NewOutbound(options *TransportOptions) (*Outbound, error) {
	if options.RelayAddr == "" {
		return nil, fmt.Errorf("chimney outbound: relay_addr is required")
	}
	if options.SharedKey == "" {
		return nil, fmt.Errorf("chimney outbound: shared_key is required")
	}

	clientCfg := &config.ClientConfig{
		RelayAddr:      options.RelayAddr,
		SharedKey:      options.SharedKey,
		BrowserProfile: options.BrowserProfile,
	}
	c := client.New(clientCfg)

	return &Outbound{
		client:  c,
		options: options,
	}, nil
}

// DialContext establishes a covert tunnel connection through the Chimney relay.
// The returned net.Conn carries covert data through a TLS parasitic session.
func (o *Outbound) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	o.access.Lock()
	if o.closed {
		o.access.Unlock()
		return nil, fmt.Errorf("chimney outbound: transport closed")
	}
	o.access.Unlock()

	return o.client.Dial(ctx, network, address)
}

// Close releases client resources.
func (o *Outbound) Close() error {
	o.access.Lock()
	defer o.access.Unlock()
	o.closed = true
	return nil
}

// Type returns the transport type identifier.
func (o *Outbound) Type() string {
	return TransportTypeChimney
}
