package metrics

import (
	"sync"
	"time"
)

// BandwidthMonitor tracks upload and download bandwidth
type BandwidthMonitor struct {
	downloadSamples []int64
	uploadSamples   []int64
	mu              sync.RWMutex
	windowSize      int
}

// NewBandwidthMonitor creates a new bandwidth monitor
func NewBandwidthMonitor(windowSize int) *BandwidthMonitor {
	return &BandwidthMonitor{
		downloadSamples: make([]int64, 0, windowSize),
		uploadSamples:   make([]int64, 0, windowSize),
		windowSize:      windowSize,
	}
}

// RecordDownload records a download sample in bytes per second
func (bm *BandwidthMonitor) RecordDownload(bytesPerSecond int64) {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	bm.downloadSamples = append(bm.downloadSamples, bytesPerSecond)
	if len(bm.downloadSamples) > bm.windowSize {
		bm.downloadSamples = bm.downloadSamples[1:]
	}
}

// RecordUpload records an upload sample in bytes per second
func (bm *BandwidthMonitor) RecordUpload(bytesPerSecond int64) {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	bm.uploadSamples = append(bm.uploadSamples, bytesPerSecond)
	if len(bm.uploadSamples) > bm.windowSize {
		bm.uploadSamples = bm.uploadSamples[1:]
	}
}

// GetAverageDownload returns the average download speed in bytes per second
func (bm *BandwidthMonitor) GetAverageDownload() int64 {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	if len(bm.downloadSamples) == 0 {
		return 0
	}

	var sum int64
	for _, sample := range bm.downloadSamples {
		sum += sample
	}
	return sum / int64(len(bm.downloadSamples))
}

// GetAverageUpload returns the average upload speed in bytes per second
func (bm *BandwidthMonitor) GetAverageUpload() int64 {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	if len(bm.uploadSamples) == 0 {
		return 0
	}

	var sum int64
	for _, sample := range bm.uploadSamples {
		sum += sample
	}
	return sum / int64(len(bm.uploadSamples))
}

// Reset clears all samples
func (bm *BandwidthMonitor) Reset() {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	bm.downloadSamples = make([]int64, 0, bm.windowSize)
	bm.uploadSamples = make([]int64, 0, bm.windowSize)
}

// Sample represents a bandwidth measurement at a specific time
type Sample struct {
	Timestamp time.Time
	Bytes     int64
}

// RateLimiter limits bandwidth usage
type RateLimiter struct {
	maxBytesPerSecond int64
	mu                sync.Mutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(maxBytesPerSecond int64) *RateLimiter {
	return &RateLimiter{
		maxBytesPerSecond: maxBytesPerSecond,
	}
}

// Allow checks if a transfer of given size is allowed
func (rl *RateLimiter) Allow(bytes int64) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Simple implementation - can be enhanced with token bucket algorithm
	return bytes <= rl.maxBytesPerSecond
}
