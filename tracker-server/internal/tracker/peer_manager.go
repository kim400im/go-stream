package tracker

import (
	"sync"
	"time"
)

// PeerInfo contains peer information
type PeerInfo struct {
	ID           string
	RoomID       string
	ChunkIDs     []int
	Qualities    []string
	JoinedAt     time.Time
	LastSeen     time.Time
	UploadSpeed  int64 // bytes/s
	DownloadSpeed int64 // bytes/s
}

// PeerManager manages peer information
type PeerManager struct {
	peers   map[string]*PeerInfo
	mu      sync.RWMutex
	timeout time.Duration
}

// NewPeerManager creates a new peer manager
func NewPeerManager(timeout time.Duration) *PeerManager {
	pm := &PeerManager{
		peers:   make(map[string]*PeerInfo),
		timeout: timeout,
	}
	
	// Start cleanup goroutine
	go pm.cleanupLoop()
	
	return pm
}

// RegisterPeer registers a new peer
func (pm *PeerManager) RegisterPeer(peerID, roomID string) *PeerInfo {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	peer := &PeerInfo{
		ID:       peerID,
		RoomID:   roomID,
		ChunkIDs: make([]int, 0),
		Qualities: make([]string, 0),
		JoinedAt: time.Now(),
		LastSeen: time.Now(),
	}
	
	pm.peers[peerID] = peer
	return peer
}

// UnregisterPeer removes a peer
func (pm *PeerManager) UnregisterPeer(peerID string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	delete(pm.peers, peerID)
}

// GetPeer retrieves peer information
func (pm *PeerManager) GetPeer(peerID string) *PeerInfo {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	return pm.peers[peerID]
}

// UpdateChunks updates peer's available chunks
func (pm *PeerManager) UpdateChunks(peerID string, chunkIDs []int, qualities []string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	peer, exists := pm.peers[peerID]
	if !exists {
		return
	}
	
	peer.ChunkIDs = chunkIDs
	peer.Qualities = qualities
	peer.LastSeen = time.Now()
}

// UpdateHeartbeat updates peer's last seen time
func (pm *PeerManager) UpdateHeartbeat(peerID string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	peer, exists := pm.peers[peerID]
	if !exists {
		return
	}
	
	peer.LastSeen = time.Now()
}

// GetPeersByRoom returns all peers in a room
func (pm *PeerManager) GetPeersByRoom(roomID string) []*PeerInfo {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	peers := make([]*PeerInfo, 0)
	for _, peer := range pm.peers {
		if peer.RoomID == roomID {
			peers = append(peers, peer)
		}
	}
	
	return peers
}

// GetActivePeers returns all active peers
func (pm *PeerManager) GetActivePeers() []*PeerInfo {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	peers := make([]*PeerInfo, 0, len(pm.peers))
	for _, peer := range pm.peers {
		peers = append(peers, peer)
	}
	
	return peers
}

// cleanupLoop removes inactive peers
func (pm *PeerManager) cleanupLoop() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	for range ticker.C {
		pm.mu.Lock()
		now := time.Now()
		
		for peerID, peer := range pm.peers {
			if now.Sub(peer.LastSeen) > pm.timeout {
				delete(pm.peers, peerID)
			}
		}
		
		pm.mu.Unlock()
	}
}

// GetPeerCount returns total number of peers
func (pm *PeerManager) GetPeerCount() int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	return len(pm.peers)
}

// GetRoomPeerCount returns number of peers in a room
func (pm *PeerManager) GetRoomPeerCount(roomID string) int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	count := 0
	for _, peer := range pm.peers {
		if peer.RoomID == roomID {
			count++
		}
	}
	
	return count
}
