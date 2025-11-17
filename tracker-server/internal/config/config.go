package config

import (
	"encoding/json"
	"os"
)

// Config holds tracker server configuration
type Config struct {
	Server   ServerConfig   `json:"server"`
	Tracker  TrackerConfig  `json:"tracker"`
	Metrics  MetricsConfig  `json:"metrics"`
}

// ServerConfig holds HTTP/WebSocket server settings
type ServerConfig struct {
	Host         string `json:"host"`
	Port         int    `json:"port"`
	ReadTimeout  int    `json:"read_timeout"`  // seconds
	WriteTimeout int    `json:"write_timeout"` // seconds
}

// TrackerConfig holds tracker settings
type TrackerConfig struct {
	PeerTimeout      int `json:"peer_timeout"`       // seconds
	HeartbeatInterval int `json:"heartbeat_interval"` // seconds
	MaxPeersPerRoom  int `json:"max_peers_per_room"`
}

// MetricsConfig holds metrics settings
type MetricsConfig struct {
	Enabled         bool   `json:"enabled"`
	CollectInterval int    `json:"collect_interval"` // seconds
	RetentionDays   int    `json:"retention_days"`
	OutputPath      string `json:"output_path"`
}

// Default returns default configuration
func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Host:         "0.0.0.0",
			Port:         8080,
			ReadTimeout:  15,
			WriteTimeout: 15,
		},
		Tracker: TrackerConfig{
			PeerTimeout:      30,
			HeartbeatInterval: 10,
			MaxPeersPerRoom:  1000,
		},
		Metrics: MetricsConfig{
			Enabled:         true,
			CollectInterval: 5,
			RetentionDays:   7,
			OutputPath:      "./data/metrics",
		},
	}
}

// Load loads configuration from file
func Load(filename string) (*Config, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Default(), nil // Return default if file not found
	}
	defer file.Close()
	
	cfg := Default()
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(cfg); err != nil {
		return nil, err
	}
	
	return cfg, nil
}

// Save saves configuration to file
func (c *Config) Save(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(c)
}
