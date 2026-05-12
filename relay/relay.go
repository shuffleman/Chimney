// Package relay provides a public type alias for the Chimney relay.
// This re-exports the Relay type from the internal relay package for external consumers.
package relay

import "github.com/shuffleman/Chimney/internal/relay"

// Relay is a Chimney relay server that handles TLS pass-through with
// transcript-bound authentication.
type Relay = relay.Relay

// New creates a new Relay with the given configuration.
var New = relay.New
