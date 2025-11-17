package p2p

import (
	"time"

	"p2p-streaming/desktop-app/internal/webrtc"
	"p2p-streaming/desktop-app/pkg/utils"
)

// TrackerClient manages communication with the tracker server
type TrackerClient struct {
	signalingClient  *webrtc.SignalingClient
	announceInterval time.Duration
	stopChan         chan struct{}
	running          bool
}

// NewTrackerClient creates a new tracker client
func NewTrackerClient(sigClient *webrtc.SignalingClient, announceInterval time.Duration) *TrackerClient {
	return &TrackerClient{
		signalingClient:  sigClient,
		announceInterval: announceInterval,
		stopChan:         make(chan struct{}),
	}
}

// Start starts the tracker client
func (tc *TrackerClient) Start() {
	if tc.running {
		return
	}
	
	tc.running = true
	go tc.announceLoop()
	
	utils.Info("Tracker client started")
}

// Stop stops the tracker client
func (tc *TrackerClient) Stop() {
	if !tc.running {
		return
	}
	
	tc.running = false
	close(tc.stopChan)
	
	utils.Info("Tracker client stopped")
}

// Announce announces available chunks to the tracker
func (tc *TrackerClient) Announce(chunkIDs []int, qualities []string) error {
	return tc.signalingClient.Announce(chunkIDs, qualities)
}

// QueryPeers queries for peers with a specific chunk
func (tc *TrackerClient) QueryPeers(chunkID int, quality string) error {
	return tc.signalingClient.QueryPeers(chunkID, quality)
}

// announceLoop periodically announces to the tracker
func (tc *TrackerClient) announceLoop() {
	ticker := time.NewTicker(tc.announceInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			// Periodic announce would happen here
			// In practice, this would get chunk list from cache and announce
			utils.Debug("Periodic tracker announce")
			
		case <-tc.stopChan:
			return
		}
	}
}

// IsConnected checks if connected to tracker
func (tc *TrackerClient) IsConnected() bool {
	return tc.running
}
