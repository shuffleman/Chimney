// Package client provides a public type alias for the Chimney client.
// This re-exports the Client type from the internal client package for external consumers.
package client

import "github.com/shuffleman/Chimney/internal/client"

// Client is a Chimney client that connects to a relay, authenticates via
// AuthFrame, and establishes a covert tunnel.
type Client = client.Client

// New creates a new Client with the given configuration.
var New = client.New
