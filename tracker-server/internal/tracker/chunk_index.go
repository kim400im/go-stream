package tracker

import (
	"fmt"
	"sync"
)

// ChunkKey uniquely identifies a chunk
type ChunkKey struct {
	RoomID  string
	ChunkID int
	Quality string
}

// String returns string representation of chunk key
func (ck ChunkKey) String() string {
	return fmt.Sprintf("%s-%d-%s", ck.RoomID, ck.ChunkID, ck.Quality)
}

// ChunkIndex maintains an index of which peers have which chunks
type ChunkIndex struct {
	// chunkToPeers maps chunk key to list of peer IDs
	chunkToPeers map[string][]string
	
	// peerToChunks maps peer ID to list of chunk keys
	peerToChunks map[string][]ChunkKey
	
	mu sync.RWMutex
}

// NewChunkIndex creates a new chunk index
func NewChunkIndex() *ChunkIndex {
	return &ChunkIndex{
		chunkToPeers: make(map[string][]string),
		peerToChunks: make(map[string][]ChunkKey),
	}
}

// AddChunk adds a chunk for a peer
func (ci *ChunkIndex) AddChunk(peerID, roomID string, chunkID int, quality string) {
	ci.mu.Lock()
	defer ci.mu.Unlock()
	
	key := ChunkKey{
		RoomID:  roomID,
		ChunkID: chunkID,
		Quality: quality,
	}
	
	keyStr := key.String()
	
	// Add peer to chunk's peer list
	peers := ci.chunkToPeers[keyStr]
	if !contains(peers, peerID) {
		ci.chunkToPeers[keyStr] = append(peers, peerID)
	}
	
	// Add chunk to peer's chunk list
	chunks := ci.peerToChunks[peerID]
	if !containsChunk(chunks, key) {
		ci.peerToChunks[peerID] = append(chunks, key)
	}
}

// RemovePeer removes all chunks for a peer
func (ci *ChunkIndex) RemovePeer(peerID string) {
	ci.mu.Lock()
	defer ci.mu.Unlock()
	
	// Get all chunks for this peer
	chunks := ci.peerToChunks[peerID]
	
	// Remove peer from each chunk's peer list
	for _, chunk := range chunks {
		keyStr := chunk.String()
		peers := ci.chunkToPeers[keyStr]
		ci.chunkToPeers[keyStr] = removeString(peers, peerID)
		
		// Clean up empty chunk entries
		if len(ci.chunkToPeers[keyStr]) == 0 {
			delete(ci.chunkToPeers, keyStr)
		}
	}
	
	// Remove peer's chunk list
	delete(ci.peerToChunks, peerID)
}

// GetPeersWithChunk returns all peers that have a specific chunk
func (ci *ChunkIndex) GetPeersWithChunk(roomID string, chunkID int, quality string) []string {
	ci.mu.RLock()
	defer ci.mu.RUnlock()
	
	key := ChunkKey{
		RoomID:  roomID,
		ChunkID: chunkID,
		Quality: quality,
	}
	
	peers := ci.chunkToPeers[key.String()]
	
	// Return a copy to avoid race conditions
	result := make([]string, len(peers))
	copy(result, peers)
	
	return result
}

// GetChunksForPeer returns all chunks a peer has
func (ci *ChunkIndex) GetChunksForPeer(peerID string) []ChunkKey {
	ci.mu.RLock()
	defer ci.mu.RUnlock()
	
	chunks := ci.peerToChunks[peerID]
	
	// Return a copy
	result := make([]ChunkKey, len(chunks))
	copy(result, chunks)
	
	return result
}

// UpdatePeerChunks updates all chunks for a peer
func (ci *ChunkIndex) UpdatePeerChunks(peerID, roomID string, chunkIDs []int, qualities []string) {
	ci.mu.Lock()
	defer ci.mu.Unlock()
	
	// Remove old chunks
	oldChunks := ci.peerToChunks[peerID]
	for _, chunk := range oldChunks {
		keyStr := chunk.String()
		peers := ci.chunkToPeers[keyStr]
		ci.chunkToPeers[keyStr] = removeString(peers, peerID)
		
		if len(ci.chunkToPeers[keyStr]) == 0 {
			delete(ci.chunkToPeers, keyStr)
		}
	}
	
	// Add new chunks
	newChunks := make([]ChunkKey, 0)
	for _, chunkID := range chunkIDs {
		for _, quality := range qualities {
			key := ChunkKey{
				RoomID:  roomID,
				ChunkID: chunkID,
				Quality: quality,
			}
			
			keyStr := key.String()
			
			peers := ci.chunkToPeers[keyStr]
			if !contains(peers, peerID) {
				ci.chunkToPeers[keyStr] = append(peers, peerID)
			}
			
			newChunks = append(newChunks, key)
		}
	}
	
	ci.peerToChunks[peerID] = newChunks
}

// GetChunkCount returns the number of unique chunks
func (ci *ChunkIndex) GetChunkCount() int {
	ci.mu.RLock()
	defer ci.mu.RUnlock()
	
	return len(ci.chunkToPeers)
}

// GetPeerChunkCount returns the number of chunks a peer has
func (ci *ChunkIndex) GetPeerChunkCount(peerID string) int {
	ci.mu.RLock()
	defer ci.mu.RUnlock()
	
	return len(ci.peerToChunks[peerID])
}

// Helper functions

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func containsChunk(slice []ChunkKey, item ChunkKey) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func removeString(slice []string, item string) []string {
	result := make([]string, 0, len(slice))
	for _, s := range slice {
		if s != item {
			result = append(result, s)
		}
	}
	return result
}
