//go:build xray

package xray

import (
	"context"
	"fmt"
	"net"

	"github.com/chimney-project/chimney/internal/client"
	"github.com/chimney-project/chimney/internal/config"
)

// Dial establishes a covert tunnel connection through the Chimney relay.
// This function is registered as the Xray transport dialer for protocol "chimney".
//
// Xray calls this when an outbound connection uses transport protocol "chimney".
// The connection appears as a normal HTTPS connection to the relay server,
// but carries covert data through the TLS parasitic session.
func Dial(
	ctx context.Context,
	dest string, // relay address (host:port), used as TLS SNI
	streamSettings interface{}, // Xray's StreamSettings, contains ProtocolSettings
) (net.Conn, error) {
	cfg, err := extractConfig(streamSettings)
	if err != nil {
		return nil, err
	}

	clientCfg := &config.ClientConfig{
		RelayAddr:      cfg.RelayAddr,
		SharedKey:      cfg.SharedKey,
		BrowserProfile: cfg.BrowserProfile,
	}
	c := client.New(clientCfg)
	return c.Dial(ctx, "tcp", dest)
}

// extractConfig extracts Chimney Config from Xray StreamSettings.
func extractConfig(streamSettings interface{}) (*Config, error) {
	if cfg, ok := streamSettings.(*Config); ok {
		return cfg, nil
	}

	if m, ok := streamSettings.(map[string]interface{}); ok {
		cfg := &Config{}
		if v, ok := m["relay_addr"].(string); ok {
			cfg.RelayAddr = v
		}
		if v, ok := m["shared_key"].(string); ok {
			cfg.SharedKey = v
		}
		if v, ok := m["browser_profile"].(string); ok {
			cfg.BrowserProfile = v
		}
		if v, ok := m["origin_addr"].(string); ok {
			cfg.OriginAddr = v
		}
		if v, ok := m["replay_window"].(string); ok {
			cfg.ReplayWindow = v
		}
		return cfg, nil
	}

	return nil, fmt.Errorf("chimney dialer: invalid stream settings: expected Chimney Config or map")
}

// init registers the Chimney transport dialer with Xray.
//
// The integrator should uncomment the RegisterTransportDialer call
// after copying this file into the Xray source tree:
//
//	internet.RegisterTransportDialer("chimney", Dial)
func init() {
	_ = Dial
}
