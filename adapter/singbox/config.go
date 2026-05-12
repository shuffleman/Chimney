//go:build singbox

package singbox

// TransportTypeChimney is the sing-box transport type identifier for Chimney.
const TransportTypeChimney = "chimney"

// TransportOptions defines the Chimney transport configuration for sing-box.
// This struct is deserialized from the sing-box JSON config's
// outbound/inbound transport settings.
//
// JSON config example (outbound):
//
//	{
//	  "type": "vless",
//	  "transport": {
//	    "type": "chimney",
//	    "relay_addr": "relay.example.com:443",
//	    "shared_key": "my-secret-key",
//	    "browser_profile": "chrome"
//	  }
//	}
//
// JSON config example (inbound):
//
//	{
//	  "type": "vless",
//	  "transport": {
//	    "type": "chimney",
//	    "origin_addr": "real-origin.example.com:443",
//	    "shared_key": "my-secret-key",
//	    "sni_map": {
//	      "example.com": "origin.internal:443"
//	    },
//	    "replay_window": "30s"
//	  }
//	}
type TransportOptions struct {
	// RelayAddr is the address of the Chimney relay server (host:port).
	// Required for outbound (client) connections.
	RelayAddr string `json:"relay_addr"`

	// SharedKey is the pre-shared key for transcript-bound authentication.
	SharedKey string `json:"shared_key"`

	// BrowserProfile selects the TLS fingerprint profile.
	// Valid values: "chrome", "firefox", "safari", "ios", "android".
	BrowserProfile string `json:"browser_profile,omitempty"`

	// OriginAddr is the default origin server address (host:port).
	// Required for inbound (server) connections.
	OriginAddr string `json:"origin_addr,omitempty"`

	// SNIMap maps SNI hostnames to origin addresses.
	// Used by the inbound for SNI-based origin routing.
	SNIMap map[string]string `json:"sni_map,omitempty"`

	// ReplayWindow is the time window for replay protection (e.g., "30s").
	ReplayWindow string `json:"replay_window,omitempty"`
}
