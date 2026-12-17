package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server        ServerConfig        `yaml:"server"`
	Database      DatabaseConfig      `yaml:"database"`
	User          UserConfig          `yaml:"user"`
	Sync          SyncConfig          `yaml:"sync"`
	Notifications NotificationsConfig `yaml:"notifications"`
	Logging       LoggingConfig       `yaml:"logging"`
}

type ServerConfig struct {
	Host          string `yaml:"host"`
	HTTPPort      int    `yaml:"http_port"`
	TCPPort       int    `yaml:"tcp_port"`
	UDPPort       int    `yaml:"udp_port"`
	GRPCPort      int    `yaml:"grpc_port"`
	WebSocketPort int    `yaml:"websocket_port"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type UserConfig struct {
	Username string `yaml:"username"`
	Token    string `yaml:"token"`
}

type SyncConfig struct {
	AutoSync           bool   `yaml:"auto_sync"`
	ConflictResolution string `yaml:"conflict_resolution"`
}

type NotificationsConfig struct {
	Enabled bool `yaml:"enabled"`
	Sound   bool `yaml:"sound"`
}

type LoggingConfig struct {
	Level string `yaml:"level"`
	Path  string `yaml:"path"`
}

var (
	globalConfig *Config
	configOnce   sync.Once
	configMu     sync.RWMutex
)

func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Host:          "localhost",
			HTTPPort:      8080,
			TCPPort:       9090,
			UDPPort:       9091,
			GRPCPort:      9092,
			WebSocketPort: 9093,
		},
		Database: DatabaseConfig{
			Path: "../../data/mangahub.db",
		},
		User: UserConfig{
			Username: "",
			Token:    "",
		},
		Sync: SyncConfig{
			AutoSync:           true,
			ConflictResolution: "last_write_wins",
		},
		Notifications: NotificationsConfig{
			Enabled: true,
			Sound:   false,
		},
		Logging: LoggingConfig{
			Level: "info",
			Path:  "~/.mangahub/logs/",
		},
	}
}

// Load loads configuration from a YAML file
func Load(path string) (*Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return cfg, nil
}

// LoadDefault loads configuration from the default location (config.yaml in working directory or project root)
func LoadDefault() (*Config, error) {
	// Try current directory first
	if cfg, err := Load("config.yaml"); err == nil {
		return cfg, nil
	}

	// Try project root (two levels up from cmd/*)
	if cfg, err := Load("../../config.yaml"); err == nil {
		return cfg, nil
	}

	// Try finding config relative to executable
	execPath, err := os.Executable()
	if err == nil {
		execDir := filepath.Dir(execPath)
		if cfg, err := Load(filepath.Join(execDir, "config.yaml")); err == nil {
			return cfg, nil
		}
		// Also try two levels up from executable
		if cfg, err := Load(filepath.Join(execDir, "../../config.yaml")); err == nil {
			return cfg, nil
		}
	}

	// Return default config if no file found
	return Default(), nil
}

// Init initializes the global configuration
func Init(path string) error {
	var err error
	configOnce.Do(func() {
		if path != "" {
			globalConfig, err = Load(path)
		} else {
			globalConfig, err = LoadDefault()
		}
	})
	return err
}

// Get returns the global configuration
// Panics if Init has not been called
func Get() *Config {
	configMu.RLock()
	defer configMu.RUnlock()

	if globalConfig == nil {
		// Auto-initialize with defaults if not explicitly initialized
		globalConfig, _ = LoadDefault()
	}
	return globalConfig
}

// ServerAddress returns formatted server address for HTTP
func (c *Config) HTTPAddress() string {
	return fmt.Sprintf(":%d", c.Server.HTTPPort)
}

// TCPAddress returns formatted TCP server address
func (c *Config) TCPAddress() string {
	return fmt.Sprintf(":%d", c.Server.TCPPort)
}

// UDPAddress returns formatted UDP server address
func (c *Config) UDPAddress() string {
	return fmt.Sprintf(":%d", c.Server.UDPPort)
}

// GRPCAddress returns formatted gRPC server address
func (c *Config) GRPCAddress() string {
	return fmt.Sprintf(":%d", c.Server.GRPCPort)
}

// WebSocketAddress returns formatted WebSocket server address
func (c *Config) WebSocketAddress() string {
	return fmt.Sprintf(":%d", c.Server.WebSocketPort)
}

// FullTCPAddress returns the full TCP address with host
func (c *Config) FullTCPAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.TCPPort)
}

// FullUDPAddress returns the full UDP address with host
func (c *Config) FullUDPAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.UDPPort)
}

// FullGRPCAddress returns the full gRPC address with host
func (c *Config) FullGRPCAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.GRPCPort)
}
