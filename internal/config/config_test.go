package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	content := `
[relay]
listen_addr = "0.0.0.0:443"

[origin]
default = "127.0.0.1:8443"

[origin.sni_map]
"example.com" = "93.184.216.34:443"

[auth]
shared_key = "test-secret-key"
replay_window = "30s"

[mimicry]
browser_profile = "chrome"
`
	tmpFile, err := os.CreateTemp("", "config-*.toml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	cfg, err := Load(tmpFile.Name())
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	if cfg.Relay.ListenAddr != "0.0.0.0:443" {
		t.Errorf("expected listen_addr '0.0.0.0:443', got '%s'", cfg.Relay.ListenAddr)
	}
	if cfg.Origin.Default != "127.0.0.1:8443" {
		t.Errorf("expected default '127.0.0.1:8443', got '%s'", cfg.Origin.Default)
	}
	if cfg.Origin.SNIMap["example.com"] != "93.184.216.34:443" {
		t.Errorf("SNI map not loaded correctly")
	}
	if cfg.Auth.SharedKey != "test-secret-key" {
		t.Errorf("shared_key not loaded")
	}
	if cfg.Mimicry.BrowserProfile != "chrome" {
		t.Errorf("expected chrome, got %s", cfg.Mimicry.BrowserProfile)
	}
}

func TestLoadClientConfig(t *testing.T) {
	content := `
relay_addr = "relay.example.com:443"
shared_key = "client-secret"
socks5_addr = "127.0.0.1:1080"
browser_profile = "firefox"
`
	tmpFile, err := os.CreateTemp("", "client-config-*.toml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	cfg, err := LoadClient(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadClient error: %v", err)
	}

	if cfg.RelayAddr != "relay.example.com:443" {
		t.Errorf("expected relay_addr 'relay.example.com:443', got '%s'", cfg.RelayAddr)
	}
	if cfg.BrowserProfile != "firefox" {
		t.Errorf("expected firefox, got %s", cfg.BrowserProfile)
	}
}

func TestLoadClientConfigMissingRelay(t *testing.T) {
	content := `
shared_key = "test"
`
	tmpFile, err := os.CreateTemp("", "client-config-*.toml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	_, err = LoadClient(tmpFile.Name())
	if err == nil {
		t.Error("expected error for missing relay_addr")
	}
}

func TestLoadConfigFileNotExist(t *testing.T) {
	_, err := Load("/nonexistent/config.toml")
	if err == nil {
		t.Error("expected error for missing file")
	}
}
