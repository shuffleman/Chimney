// Package adapter defines the public integration interfaces for Chimney transport.
//
// These interfaces are implemented by the Xray-core and sing-box adapter packages
// to bridge Chimney's transport layer into their respective plugin systems.
package adapter

import (
	"context"
	"net"
)

// TransportDialer is the client-side interface for establishing covert tunnels.
// Implementations wrap Chimney's client.Client to produce net.Conn instances
// that carry covert data through TLS parasitic sessions.
type TransportDialer interface {
	// DialContext establishes a covert tunnel connection through the Chimney relay.
	// The address parameter is used as the TLS SNI for the relay connection.
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

// TransportListener is the server-side interface for accepting covert tunnel connections.
// Implementations wrap Chimney's relay to accept inbound connections and route
// authenticated sessions to a handler callback.
type TransportListener interface {
	// Network returns the supported network types (e.g., ["tcp"]).
	Network() []string

	// Serve accepts connections from the provided listener and processes them
	// through the Chimney relay pipeline. Authenticated covert connections are
	// passed to the registered handler.
	Serve(listener net.Listener) error

	// Close shuts down the listener and releases resources.
	Close() error
}

// ConnHandler receives authenticated covert connections from the TransportListener.
type ConnHandler func(ctx context.Context, conn net.Conn)
