package tracker

import (
	"log"
	"time"
)

// Tracker coordinates peer management and chunk indexing
type Tracker struct {
	peerManager *PeerManager
	chunkIndex  *ChunkIndex
}

// NewTracker creates a new tracker
func NewTracker(peerTimeout time.Duration) *Tracker {
	return &Tracker{
		peerManager: NewPeerManager(peerTimeout),
		chunkIndex:  NewChunkIndex(),
	}
}

// Announce handles peer announce messages
func (t *Tracker) Announce(peerID, roomID string, chunkIDs []int, qualities []string) {
	// Update peer manager
	peer := t.peerManager.GetPeer(peerID)
	if peer == nil {
		peer = t.peerManager.RegisterPeer(peerID, roomID)
		log.Printf("Peer registered: %s in room %s", peerID, roomID)
	}
	
	t.peerManager.UpdateChunks(peerID, chunkIDs, qualities)
	
	// Update chunk index
	t.chunkIndex.UpdatePeerChunks(peerID, roomID, chunkIDs, qualities)
	
	log.Printf("Peer %s announced %d chunks with %d qualities", peerID, len(chunkIDs), len(qualities))
}

// Query finds peers with a specific chunk
func (t *Tracker) Query(roomID string, chunkID int, quality string) []string {
	peerIDs := t.chunkIndex.GetPeersWithChunk(roomID, chunkID, quality)
	log.Printf("Query: chunk %d quality %s -> %d peers", chunkID, quality, len(peerIDs))
	return peerIDs
}

// PeerJoin handles peer join
func (t *Tracker) PeerJoin(peerID, roomID string) {
	t.peerManager.RegisterPeer(peerID, roomID)
	log.Printf("Peer %s joined room %s", peerID, roomID)
}

// PeerLeave handles peer leave
func (t *Tracker) PeerLeave(peerID string) {
	t.peerManager.UnregisterPeer(peerID)
	t.chunkIndex.RemovePeer(peerID)
	log.Printf("Peer %s left", peerID)
}

// Heartbeat updates peer's last seen time
func (t *Tracker) Heartbeat(peerID string) {
	t.peerManager.UpdateHeartbeat(peerID)
}

// GetStats returns tracker statistics
func (t *Tracker) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"total_peers":  t.peerManager.GetPeerCount(),
		"total_chunks": t.chunkIndex.GetChunkCount(),
	}
}

// GetPeerManager returns the peer manager
func (t *Tracker) GetPeerManager() *PeerManager {
	return t.peerManager
}

// GetChunkIndex returns the chunk index
func (t *Tracker) GetChunkIndex() *ChunkIndex {
	return t.chunkIndex
}
