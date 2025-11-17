package streaming

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"p2p-streaming/desktop-app/internal/cache"
	"p2p-streaming/desktop-app/internal/p2p"
	"p2p-streaming/desktop-app/pkg/protocol"
	"p2p-streaming/desktop-app/pkg/utils"
)

// ChunkFetcher handles fetching chunks via P2P with HTTP fallback
type ChunkFetcher struct {
	p2pManager     *p2p.Manager
	cacheManager   *cache.Manager
	streamerURL    string
	fetchingChunks map[int]bool
	mu             sync.RWMutex
	httpClient     *http.Client
	stats          FetchStats
}

// FetchStats tracks fetching statistics
type FetchStats struct {
	TotalFetched     int
	P2PFetched       int
	HTTPFetched      int
	FailedFetches    int
	AverageFetchTime time.Duration
	mu               sync.RWMutex
}

// NewChunkFetcher creates a new chunk fetcher
func NewChunkFetcher(p2pManager *p2p.Manager, cacheManager *cache.Manager, streamerURL string) *ChunkFetcher {
	return &ChunkFetcher{
		p2pManager:     p2pManager,
		cacheManager:   cacheManager,
		streamerURL:    streamerURL,
		fetchingChunks: make(map[int]bool),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchChunk fetches a chunk, trying P2P first, then HTTP fallback
func (cf *ChunkFetcher) FetchChunk(chunkID int, quality string) (*protocol.Chunk, error) {
	// Check if already in cache
	if chunk, err := cf.cacheManager.GetChunk(chunkID, quality); err == nil {
		utils.Debug("Chunk %d found in cache", chunkID)
		return chunk, nil
	}

	// Check if already fetching
	cf.mu.Lock()
	if cf.fetchingChunks[chunkID] {
		cf.mu.Unlock()
		// Wait a bit for the other fetch to complete
		time.Sleep(100 * time.Millisecond)
		// Try cache again
		if chunk, err := cf.cacheManager.GetChunk(chunkID, quality); err == nil {
			return chunk, nil
		}
		return nil, fmt.Errorf("chunk %d is being fetched by another request", chunkID)
	}
	cf.fetchingChunks[chunkID] = true
	cf.mu.Unlock()

	defer func() {
		cf.mu.Lock()
		delete(cf.fetchingChunks, chunkID)
		cf.mu.Unlock()
	}()

	startTime := time.Now()

	// Try P2P first
	utils.Info("Attempting P2P fetch for chunk %d", chunkID)
	chunk, err := cf.fetchViaP2P(chunkID, quality)
	if err == nil {
		fetchTime := time.Since(startTime)
		cf.updateStats(true, fetchTime)
		utils.Info("✅ Chunk %d fetched via P2P in %v", chunkID, fetchTime)

		// Store in cache
		if err := cf.cacheManager.StoreChunk(chunk); err != nil {
			utils.Warn("Failed to cache chunk %d: %v", chunkID, err)
		}

		return chunk, nil
	}

	utils.Warn("P2P fetch failed for chunk %d: %v, trying HTTP fallback", chunkID, err)

	// Fallback to HTTP
	chunk, err = cf.fetchViaHTTP(chunkID, quality)
	if err != nil {
		fetchTime := time.Since(startTime)
		cf.updateStats(false, fetchTime)
		cf.stats.mu.Lock()
		cf.stats.FailedFetches++
		cf.stats.mu.Unlock()
		return nil, fmt.Errorf("failed to fetch chunk %d via P2P and HTTP: %v", chunkID, err)
	}

	fetchTime := time.Since(startTime)
	cf.updateStats(false, fetchTime)
	utils.Info("✅ Chunk %d fetched via HTTP in %v", chunkID, fetchTime)

	// Store in cache
	if err := cf.cacheManager.StoreChunk(chunk); err != nil {
		utils.Warn("Failed to cache chunk %d: %v", chunkID, err)
	}

	return chunk, nil
}

// fetchViaP2P attempts to fetch chunk via P2P network
func (cf *ChunkFetcher) fetchViaP2P(chunkID int, quality string) (*protocol.Chunk, error) {
	// Check if we have any peers
	peerCount := cf.p2pManager.GetPeerCount()
	if peerCount == 0 {
		return nil, fmt.Errorf("no peers available")
	}

	// Get peers that have this chunk
	peers := cf.p2pManager.GetPeersWithChunk(chunkID, quality)
	if len(peers) == 0 {
		return nil, fmt.Errorf("no peers have chunk %d", chunkID)
	}

	utils.Info("Found %d peer(s) with chunk %d, attempting P2P fetch", len(peers), chunkID)

	// Try to fetch from each peer until successful
	var lastErr error
	for _, peerID := range peers {
		utils.Info("Requesting chunk %d from peer %s via P2P", chunkID, utils.ShortID(peerID))

		chunk, err := cf.p2pManager.RequestChunk(peerID, chunkID, quality)
		if err == nil && chunk != nil {
			utils.Info("✅ Successfully fetched chunk %d via P2P from %s (%d bytes)",
				chunkID, utils.ShortID(peerID), len(chunk.Data))
			return chunk, nil
		}

		lastErr = err
		utils.Warn("Failed to fetch chunk %d from peer %s: %v", chunkID, utils.ShortID(peerID), err)
	}

	// All peers failed
	if lastErr != nil {
		return nil, fmt.Errorf("all peers failed: %v", lastErr)
	}

	return nil, fmt.Errorf("failed to fetch chunk %d from %d peer(s)", chunkID, len(peers))
}

// fetchViaHTTP fetches chunk via HTTP from streamer
func (cf *ChunkFetcher) fetchViaHTTP(chunkID int, quality string) (*protocol.Chunk, error) {
	url := fmt.Sprintf("%s/api/chunk/%d", cf.streamerURL, chunkID)

	utils.Debug("Fetching chunk %d from HTTP: %s", chunkID, url)

	resp, err := cf.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	// Read chunk data
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	chunk := &protocol.Chunk{
		ID:      chunkID,
		Quality: quality,
		Data:    data,
		Size:    int64(len(data)),
	}

	return chunk, nil
}

// FetchPlaylist fetches the HLS playlist from streamer
func (cf *ChunkFetcher) FetchPlaylist() ([]byte, error) {
	url := fmt.Sprintf("%s/api/playlist.m3u8", cf.streamerURL)

	utils.Debug("Fetching playlist from: %s", url)

	resp, err := cf.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch playlist: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("playlist HTTP error: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read playlist: %v", err)
	}

	return data, nil
}

// GetStats returns fetch statistics
func (cf *ChunkFetcher) GetStats() map[string]interface{} {
	cf.stats.mu.RLock()
	defer cf.stats.mu.RUnlock()

	p2pRatio := 0.0
	if cf.stats.TotalFetched > 0 {
		p2pRatio = float64(cf.stats.P2PFetched) / float64(cf.stats.TotalFetched) * 100
	}

	return map[string]interface{}{
		"total_fetched":     cf.stats.TotalFetched,
		"p2p_fetched":       cf.stats.P2PFetched,
		"http_fetched":      cf.stats.HTTPFetched,
		"failed_fetches":    cf.stats.FailedFetches,
		"p2p_ratio":         p2pRatio,
		"avg_fetch_time_ms": cf.stats.AverageFetchTime.Milliseconds(),
	}
}

// updateStats updates fetch statistics
func (cf *ChunkFetcher) updateStats(viaP2P bool, fetchTime time.Duration) {
	cf.stats.mu.Lock()
	defer cf.stats.mu.Unlock()

	cf.stats.TotalFetched++
	if viaP2P {
		cf.stats.P2PFetched++
	} else {
		cf.stats.HTTPFetched++
	}

	// Update average fetch time
	if cf.stats.AverageFetchTime == 0 {
		cf.stats.AverageFetchTime = fetchTime
	} else {
		cf.stats.AverageFetchTime = (cf.stats.AverageFetchTime + fetchTime) / 2
	}
}

// PrefetchChunk prefetches a chunk in the background
func (cf *ChunkFetcher) PrefetchChunk(chunkID int, quality string) {
	go func() {
		_, err := cf.FetchChunk(chunkID, quality)
		if err != nil {
			utils.Debug("Prefetch failed for chunk %d: %v", chunkID, err)
		}
	}()
}

// PrefetchNextChunks prefetches the next N chunks
func (cf *ChunkFetcher) PrefetchNextChunks(currentChunkID int, count int, quality string) {
	for i := 1; i <= count; i++ {
		nextChunkID := currentChunkID + i
		cf.PrefetchChunk(nextChunkID, quality)
	}
}
