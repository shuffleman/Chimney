//go:build xray

package xray

// Config defines the Chimney transport configuration for Xray-core.
// This struct is registered as a protocol config creator and deserialized
// from the Xray JSON/protobuf config's transport_settings section.
//
// JSON config example:
//
//	{
//	  "protocol": "chimney",
//	  "settings": {
//	    "relay_addr": "relay.example.com:443",
//	    "shared_key": "my-secret-key",
//	    "origin_addr": "real-origin.example.com:443",
//	    "browser_profile": "chrome",
//	    "replay_window": "30s"
//	  }
//	}
type Config struct {
	// RelayAddr is the address of the Chimney relay server (host:port).
	RelayAddr string `json:"relay_addr"`

	// SharedKey is the pre-shared key for transcript-bound authentication.
	SharedKey string `json:"shared_key"`

	// BrowserProfile selects the TLS fingerprint profile.
	// Valid values: "chrome", "firefox", "safari", "ios", "android".
	BrowserProfile string `json:"browser_profile"`

	// OriginAddr is the default origin server address (host:port).
	// Used by the listener to determine where to forward passthrough traffic.
	OriginAddr string `json:"origin_addr"`

	// SNIMap maps SNI hostnames to origin addresses.
	// Used by the listener for SNI-based origin routing.
	SNIMap map[string]string `json:"sni_map"`

	// ReplayWindow is the time window for replay protection (e.g., "30s").
	ReplayWindow string `json:"replay_window"`
}

// ProtocolName returns the Xray transport protocol identifier.
func (c *Config) ProtocolName() string {
	return "chimney"
}
