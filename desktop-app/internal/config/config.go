package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	PeerID       string          `json:"peer_id"`
	RoomID       string          `json:"room_id"`
	TrackerURL   string          `json:"tracker_url"`
	LocalAPIPort int             `json:"local_api_port"`
	Cache        CacheConfig     `json:"cache"`
	Streaming    StreamingConfig `json:"streaming"`
	P2P          P2PConfig       `json:"p2p"`
}

type CacheConfig struct {
	Dir     string `json:"dir"`
	MaxSize int64  `json:"max_size"`
}

type StreamingConfig struct {
	SegmentDuration int      `json:"segment_duration"`
	Qualities       []string `json:"qualities"`
	OutputDir       string   `json:"output_dir"`
}

type P2PConfig struct {
	MaxPeers      int `json:"max_peers"`
	MaxConcurrent int `json:"max_concurrent_downloads"`
	MaxUploads    int `json:"max_uploads"`
}

func Default() *Config {
	return &Config{
		TrackerURL:   "ws://localhost:8080/ws",
		LocalAPIPort: 3000,
		Cache: CacheConfig{
			Dir:     "./data/cache",
			MaxSize: 5 * 1024 * 1024 * 1024,
		},
		Streaming: StreamingConfig{
			SegmentDuration: 5,
			Qualities:       []string{"1080p", "720p", "480p"},
			OutputDir:       "./data/segments",
		},
		P2P: P2PConfig{
			MaxPeers:      50,
			MaxConcurrent: 4,
			MaxUploads:    10,
		},
	}
}

func Load(filename string) (*Config, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Default(), nil
	}
	defer file.Close()
	
	cfg := Default()
	if err := json.NewDecoder(file).Decode(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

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
