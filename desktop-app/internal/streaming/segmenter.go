package streaming

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"p2p-streaming/desktop-app/internal/cache"
	"p2p-streaming/desktop-app/pkg/protocol"
	"p2p-streaming/desktop-app/pkg/utils"
)

// Segmenter monitors HLS segments and manages them
type Segmenter struct {
	hlsManager   *HLSManager
	cacheManager *cache.Manager
	running      bool
	stopChan     chan struct{}
	onChunkReady func(chunkID int, path string)
}

// NewSegmenter creates a new segmenter
func NewSegmenter(hlsManager *HLSManager, cacheManager *cache.Manager) *Segmenter {
	return &Segmenter{
		hlsManager:   hlsManager,
		cacheManager: cacheManager,
		running:      false,
		stopChan:     make(chan struct{}),
	}
}

// Start starts monitoring segments
func (s *Segmenter) Start() error {
	if s.running {
		return fmt.Errorf("segmenter already running")
	}

	s.running = true
	utils.Info("Segmenter started")

	// Set callback for new segments
	s.hlsManager.OnNewSegment(func(segment SegmentInfo) {
		s.handleNewSegment(segment)
	})

	// Start monitoring loop
	go s.monitorLoop()

	return nil
}

// Stop stops the segmenter
func (s *Segmenter) Stop() error {
	if !s.running {
		return nil
	}

	s.running = false
	close(s.stopChan)
	utils.Info("Segmenter stopped")
	return nil
}

// OnChunkReady sets callback for when a chunk is ready
func (s *Segmenter) OnChunkReady(callback func(chunkID int, path string)) {
	s.onChunkReady = callback
}

// monitorLoop periodically checks for new segments
func (s *Segmenter) monitorLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := s.hlsManager.ParsePlaylist(); err != nil {
				// Playlist might not exist yet, ignore error
				continue
			}
		case <-s.stopChan:
			return
		}
	}
}

// handleNewSegment processes a new segment
func (s *Segmenter) handleNewSegment(segment SegmentInfo) {
	utils.Info("New segment detected: %s (seq: %d, duration: %.2fs)",
		segment.Filename, segment.SequenceID, segment.Duration)

	// Wait a bit to ensure file is fully written
	time.Sleep(500 * time.Millisecond)

	// Check if file exists and is readable
	fileInfo, err := os.Stat(segment.Path)
	if err != nil {
		utils.Error("Failed to stat segment file: %v", err)
		return
	}

	utils.Info("Segment file size: %d bytes", fileInfo.Size())

	// Read segment file
	data, err := os.ReadFile(segment.Path)
	if err != nil {
		utils.Error("Failed to read segment file: %v", err)
		return
	}

	// Create chunk from segment data
	chunkID := segment.SequenceID
	quality := "720p" // Default quality for now

	chunk := &protocol.Chunk{
		ID:      chunkID,
		Quality: quality,
		Data:    data,
		Size:    int64(len(data)),
	}

	if err := s.cacheManager.StoreChunk(chunk); err != nil {
		utils.Error("Failed to store chunk in cache: %v", err)
		return
	}

	utils.Info("✅ Chunk %d stored in cache (%d bytes)", chunkID, len(data))

	// Notify that chunk is ready
	if s.onChunkReady != nil {
		go s.onChunkReady(chunkID, segment.Path)
	}
}

// GetCachedChunks returns list of cached chunk IDs
func (s *Segmenter) GetCachedChunks() []int {
	return s.cacheManager.GetCachedChunks()
}

// Segment segments a video file (for manual segmentation)
func Segment(inputPath, outputDir string) error {
	// This function can be used for one-time segmentation
	// For now, we use FFmpegStreamer for continuous streaming

	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("input file not found: %s", inputPath)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	// Create FFmpegStreamer for one-time segmentation
	streamer, err := NewFFmpegStreamer(inputPath, outputDir, 5)
	if err != nil {
		return err
	}

	if err := streamer.Start(); err != nil {
		return err
	}

	utils.Info("Segmentation started, output: %s", filepath.Join(outputDir, "playlist.m3u8"))
	return nil
}
