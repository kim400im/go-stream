package metrics

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

// Stats represents system statistics
type Stats struct {
	Timestamp     time.Time         `json:"timestamp"`
	TotalPeers    int               `json:"total_peers"`
	TotalRooms    int               `json:"total_rooms"`
	TotalChunks   int               `json:"total_chunks"`
	PeersByRoom   map[string]int    `json:"peers_by_room"`
	ChunksByRoom  map[string]int    `json:"chunks_by_room"`
}

// Collector collects and stores metrics
type Collector struct {
	stats      []Stats
	mu         sync.RWMutex
	maxEntries int
	outputPath string
}

// NewCollector creates a new metrics collector
func NewCollector(maxEntries int, outputPath string) *Collector {
	return &Collector{
		stats:      make([]Stats, 0, maxEntries),
		maxEntries: maxEntries,
		outputPath: outputPath,
	}
}

// Record records a new stats entry
func (c *Collector) Record(stats Stats) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	stats.Timestamp = time.Now()
	c.stats = append(c.stats, stats)
	
	// Keep only maxEntries
	if len(c.stats) > c.maxEntries {
		c.stats = c.stats[len(c.stats)-c.maxEntries:]
	}
}

// GetLatest returns the latest stats
func (c *Collector) GetLatest() *Stats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	if len(c.stats) == 0 {
		return nil
	}
	
	return &c.stats[len(c.stats)-1]
}

// GetHistory returns stats history
func (c *Collector) GetHistory(duration time.Duration) []Stats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	cutoff := time.Now().Add(-duration)
	result := make([]Stats, 0)
	
	for i := len(c.stats) - 1; i >= 0; i-- {
		if c.stats[i].Timestamp.Before(cutoff) {
			break
		}
		result = append([]Stats{c.stats[i]}, result...)
	}
	
	return result
}

// SaveToFile saves stats to a JSON file
func (c *Collector) SaveToFile(filename string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(c.stats)
}

// Clear clears all stats
func (c *Collector) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.stats = make([]Stats, 0, c.maxEntries)
}
