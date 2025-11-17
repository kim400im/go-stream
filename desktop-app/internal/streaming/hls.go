package streaming

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"p2p-streaming/desktop-app/pkg/utils"
)

// HLSManager manages HLS streaming and playlist
type HLSManager struct {
	outputDir    string
	playlistPath string
	segments     []SegmentInfo
	mu           sync.RWMutex
	onNewSegment func(SegmentInfo)
}

// SegmentInfo contains information about a segment
type SegmentInfo struct {
	Filename   string
	Path       string
	Duration   float64
	SequenceID int
}

// NewHLSManager creates a new HLS manager
func NewHLSManager(outputDir string) *HLSManager {
	return &HLSManager{
		outputDir:    outputDir,
		playlistPath: filepath.Join(outputDir, "playlist.m3u8"),
		segments:     make([]SegmentInfo, 0),
	}
}

// Start starts monitoring the HLS playlist
func (h *HLSManager) Start() error {
	utils.Info("HLS Manager started, monitoring: %s", h.playlistPath)
	return nil
}

// Stop stops the HLS manager
func (h *HLSManager) Stop() error {
	return nil
}

// OnNewSegment sets callback for when a new segment is detected
func (h *HLSManager) OnNewSegment(callback func(SegmentInfo)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onNewSegment = callback
}

// ParsePlaylist parses the m3u8 playlist file
func (h *HLSManager) ParsePlaylist() error {
	file, err := os.Open(h.playlistPath)
	if err != nil {
		return fmt.Errorf("failed to open playlist: %v", err)
	}
	defer file.Close()

	h.mu.Lock()
	defer h.mu.Unlock()

	newSegments := make([]SegmentInfo, 0)
	scanner := bufio.NewScanner(file)

	var currentDuration float64
	sequenceID := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Parse #EXTINF line for segment duration
		if strings.HasPrefix(line, "#EXTINF:") {
			parts := strings.Split(line, ":")
			if len(parts) >= 2 {
				fmt.Sscanf(parts[1], "%f", &currentDuration)
			}
		} else if strings.HasSuffix(line, ".ts") {
			// This is a segment file
			segmentInfo := SegmentInfo{
				Filename:   line,
				Path:       filepath.Join(h.outputDir, line),
				Duration:   currentDuration,
				SequenceID: sequenceID,
			}
			newSegments = append(newSegments, segmentInfo)
			sequenceID++
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading playlist: %v", err)
	}

	// Check for new segments
	oldCount := len(h.segments)
	h.segments = newSegments

	// Notify about new segments
	if h.onNewSegment != nil && len(newSegments) > oldCount {
		for i := oldCount; i < len(newSegments); i++ {
			go h.onNewSegment(newSegments[i])
		}
	}

	return nil
}

// GetSegments returns all current segments
func (h *HLSManager) GetSegments() []SegmentInfo {
	h.mu.RLock()
	defer h.mu.RUnlock()

	segments := make([]SegmentInfo, len(h.segments))
	copy(segments, h.segments)
	return segments
}

// GetSegment returns a specific segment by sequence ID
func (h *HLSManager) GetSegment(sequenceID int) (SegmentInfo, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, seg := range h.segments {
		if seg.SequenceID == sequenceID {
			return seg, nil
		}
	}

	return SegmentInfo{}, fmt.Errorf("segment %d not found", sequenceID)
}

// GetPlaylistPath returns the path to the m3u8 playlist
func (h *HLSManager) GetPlaylistPath() string {
	return h.playlistPath
}

// GetSegmentCount returns the number of segments
func (h *HLSManager) GetSegmentCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.segments)
}
