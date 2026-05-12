// Package config provides public type aliases for Chimney configuration types.
// These re-export types from the internal config package for external consumers.
package config

import "github.com/shuffleman/Chimney/internal/config"

// Config is the relay server configuration.
type Config = config.Config

// ClientConfig is the client configuration.
type ClientConfig = config.ClientConfig

// RelayConfig configures the relay listener.
type RelayConfig = config.RelayConfig

// OriginConfig configures origin server routing.
type OriginConfig = config.OriginConfig

// AuthConfig configures authentication parameters.
type AuthConfig = config.AuthConfig

// MimicryConfig configures behavior mimicry.
type MimicryConfig = config.MimicryConfig
