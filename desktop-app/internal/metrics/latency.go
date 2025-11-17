package metrics

import (
	"sync"
	"time"
)

// LatencyTracker tracks network latency measurements
type LatencyTracker struct {
	samples    []time.Duration
	mu         sync.RWMutex
	windowSize int
}

// NewLatencyTracker creates a new latency tracker
func NewLatencyTracker(windowSize int) *LatencyTracker {
	return &LatencyTracker{
		samples:    make([]time.Duration, 0, windowSize),
		windowSize: windowSize,
	}
}

// RecordLatency records a latency measurement
func (lt *LatencyTracker) RecordLatency(latency time.Duration) {
	lt.mu.Lock()
	defer lt.mu.Unlock()

	lt.samples = append(lt.samples, latency)
	if len(lt.samples) > lt.windowSize {
		lt.samples = lt.samples[1:]
	}
}

// GetAverageLatency returns the average latency
func (lt *LatencyTracker) GetAverageLatency() time.Duration {
	lt.mu.RLock()
	defer lt.mu.RUnlock()

	if len(lt.samples) == 0 {
		return 0
	}

	var sum time.Duration
	for _, sample := range lt.samples {
		sum += sample
	}
	return sum / time.Duration(len(lt.samples))
}

// GetMinLatency returns the minimum latency
func (lt *LatencyTracker) GetMinLatency() time.Duration {
	lt.mu.RLock()
	defer lt.mu.RUnlock()

	if len(lt.samples) == 0 {
		return 0
	}

	min := lt.samples[0]
	for _, sample := range lt.samples[1:] {
		if sample < min {
			min = sample
		}
	}
	return min
}

// GetMaxLatency returns the maximum latency
func (lt *LatencyTracker) GetMaxLatency() time.Duration {
	lt.mu.RLock()
	defer lt.mu.RUnlock()

	if len(lt.samples) == 0 {
		return 0
	}

	max := lt.samples[0]
	for _, sample := range lt.samples[1:] {
		if sample > max {
			max = sample
		}
	}
	return max
}

// Reset clears all samples
func (lt *LatencyTracker) Reset() {
	lt.mu.Lock()
	defer lt.mu.Unlock()

	lt.samples = make([]time.Duration, 0, lt.windowSize)
}
