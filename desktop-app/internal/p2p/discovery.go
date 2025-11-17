package p2p

import (
	"errors"
	"sync"
	"time"

	pionwebrtc "github.com/pion/webrtc/v4"
	"p2p-streaming/desktop-app/internal/webrtc"
)

// Discovery handles peer discovery through the tracker
type Discovery struct {
	signalingClient  *webrtc.SignalingClient
	connectionPool   *ConnectionPool
	peerListChannels map[string]chan []string // key: "chunkID-quality"
	mu               sync.RWMutex
}

// NewDiscovery creates a new discovery manager
func NewDiscovery(sigClient *webrtc.SignalingClient, pool *ConnectionPool) *Discovery {
	return &Discovery{
		signalingClient:  sigClient,
		connectionPool:   pool,
		peerListChannels: make(map[string]chan []string),
	}
}

// FindPeersWithChunk queries the tracker for peers with a specific chunk
func (d *Discovery) FindPeersWithChunk(chunkID int, quality string) ([]string, error) {
	// Create channel for response
	key := d.getPeerListKey(chunkID, quality)

	d.mu.Lock()
	ch := make(chan []string, 1)
	d.peerListChannels[key] = ch
	d.mu.Unlock()

	// Query the tracker
	if err := d.signalingClient.QueryPeers(chunkID, quality); err != nil {
		d.mu.Lock()
		delete(d.peerListChannels, key)
		d.mu.Unlock()
		return nil, err
	}

	// Wait for response with timeout
	select {
	case peerIDs := <-ch:
		d.mu.Lock()
		delete(d.peerListChannels, key)
		d.mu.Unlock()
		return peerIDs, nil
	case <-time.After(10 * time.Second):
		d.mu.Lock()
		delete(d.peerListChannels, key)
		d.mu.Unlock()
		return nil, errors.New("peer discovery timeout")
	}
}

// HandlePeerList handles peer list responses from the tracker
func (d *Discovery) HandlePeerList(chunkID int, quality string, peers []string) {
	key := d.getPeerListKey(chunkID, quality)

	d.mu.RLock()
	ch, exists := d.peerListChannels[key]
	d.mu.RUnlock()

	if exists {
		select {
		case ch <- peers:
		default:
		}
	}
}

// WaitForPeerList waits for a peer list response
func (d *Discovery) WaitForPeerList(chunkID int, quality string, timeout time.Duration) ([]string, error) {
	key := d.getPeerListKey(chunkID, quality)

	d.mu.RLock()
	ch, exists := d.peerListChannels[key]
	d.mu.RUnlock()

	if !exists {
		return nil, errors.New("no pending peer list request")
	}

	select {
	case peerIDs := <-ch:
		return peerIDs, nil
	case <-time.After(timeout):
		return nil, errors.New("peer list timeout")
	}
}

// getPeerListKey generates a key for peer list channels
func (d *Discovery) getPeerListKey(chunkID int, quality string) string {
	return string(rune(chunkID)) + "-" + quality
}

// GetConnectedPeers returns all currently connected peers
func (d *Discovery) GetConnectedPeers() []string {
	conns := d.connectionPool.GetAllConnections()
	peerIDs := make([]string, 0, len(conns))

	for _, conn := range conns {
		if !conn.IsClosed() && conn.GetDataChannel().IsOpen() {
			peerIDs = append(peerIDs, conn.PeerID)
		}
	}

	return peerIDs
}

// GetHealthyPeers returns peers with healthy connections
func (d *Discovery) GetHealthyPeers() []string {
	conns := d.connectionPool.GetAllConnections()
	peerIDs := make([]string, 0)

	for _, conn := range conns {
		if conn.IsClosed() {
			continue
		}

		// Check if data channel is open
		if !conn.GetDataChannel().IsOpen() {
			continue
		}

		// Check connection state
		pc := conn.GetPeerConnection()
		if pc.State() != pionwebrtc.PeerConnectionStateConnected {
			continue
		}

		peerIDs = append(peerIDs, conn.PeerID)
	}

	return peerIDs
}
