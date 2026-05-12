package config

import (
	"fmt"
	"os"
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Relay   RelayConfig   `toml:"relay"`
	Origin  OriginConfig  `toml:"origin"`
	Auth    AuthConfig    `toml:"auth"`
	Mimicry MimicryConfig `toml:"mimicry"`
}

type RelayConfig struct {
	ListenAddr string `toml:"listen_addr"`
}

type OriginConfig struct {
	Default string            `toml:"default"`
	SNIMap  map[string]string `toml:"sni_map"`
}

type AuthConfig struct {
	SharedKey     string        `toml:"shared_key"`
	ReplayWindow  time.Duration `toml:"replay_window"`
}

type MimicryConfig struct {
	BrowserProfile string `toml:"browser_profile"`
}

type ClientConfig struct {
	RelayAddr     string        `toml:"relay_addr"`
	SharedKey     string        `toml:"shared_key"`
	SOCKS5Addr    string        `toml:"socks5_addr"`
	BrowserProfile string       `toml:"browser_profile"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if cfg.Auth.ReplayWindow == 0 {
		cfg.Auth.ReplayWindow = 30 * time.Second
	}

	return &cfg, nil
}

func LoadClient(path string) (*ClientConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg ClientConfig
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if cfg.RelayAddr == "" {
		return nil, fmt.Errorf("relay_addr is required")
	}

	return &cfg, nil
}
