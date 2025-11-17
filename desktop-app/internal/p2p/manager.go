package p2p

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/pion/webrtc/v4"
	webrtcwrapper "p2p-streaming/desktop-app/internal/webrtc"
	"p2p-streaming/desktop-app/pkg/protocol"
	"p2p-streaming/desktop-app/pkg/utils"
)

// Manager manages all P2P connections and operations
type Manager struct {
	peerID             string
	roomID             string
	signalingClient    *webrtcwrapper.SignalingClient
	connectionPool     *ConnectionPool
	downloadManager    *DownloadManager
	uploadManager      *UploadManager
	discovery          *Discovery
	chunkStore         ChunkStore
	pendingRequests    map[string]chan *protocol.Chunk
	onPeerConnected    func(peerID string)
	onPeerDisconnected func(peerID string)
	mu                 sync.RWMutex
	running            bool
}

// ConnectionPool manages peer connections
type ConnectionPool struct {
	connections map[string]*Connection
	mu          sync.RWMutex
}

// NewConnectionPool creates a new connection pool
func NewConnectionPool() *ConnectionPool {
	return &ConnectionPool{
		connections: make(map[string]*Connection),
	}
}

// AddConnection adds a connection to the pool
func (cp *ConnectionPool) AddConnection(conn *Connection) {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	cp.connections[conn.PeerID] = conn
	utils.Info("Added connection to peer %s (total: %d)", utils.ShortID(conn.PeerID), len(cp.connections))
}

// RemoveConnection removes a connection from the pool
func (cp *ConnectionPool) RemoveConnection(peerID string) {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	if conn, exists := cp.connections[peerID]; exists {
		conn.Close()
		delete(cp.connections, peerID)
		utils.Info("Removed connection to peer %s (total: %d)", utils.ShortID(peerID), len(cp.connections))
	}
}

// GetConnection retrieves a connection by peer ID
func (cp *ConnectionPool) GetConnection(peerID string) *Connection {
	cp.mu.RLock()
	defer cp.mu.RUnlock()

	return cp.connections[peerID]
}

// GetAllConnections returns all connections
func (cp *ConnectionPool) GetAllConnections() []*Connection {
	cp.mu.RLock()
	defer cp.mu.RUnlock()

	conns := make([]*Connection, 0, len(cp.connections))
	for _, conn := range cp.connections {
		conns = append(conns, conn)
	}
	return conns
}

// Count returns the number of connections
func (cp *ConnectionPool) Count() int {
	cp.mu.RLock()
	defer cp.mu.RUnlock()

	return len(cp.connections)
}

// NewManager creates a new P2P manager
func NewManager(peerID, roomID, trackerURL string, chunkStore ChunkStore) (*Manager, error) {
	// Create signaling client
	sigClient := webrtcwrapper.NewSignalingClient(trackerURL, peerID, roomID, protocol.RoleViewer)

	// Create connection pool
	pool := NewConnectionPool()

	// Create managers
	downloadMgr := NewDownloadManager(pool, 4)    // Max 4 concurrent piece downloads
	uploadMgr := NewUploadManager(chunkStore, 10) // Max 10 concurrent uploads

	// Create discovery
	discovery := NewDiscovery(sigClient, pool)

	manager := &Manager{
		peerID:          peerID,
		roomID:          roomID,
		signalingClient: sigClient,
		connectionPool:  pool,
		downloadManager: downloadMgr,
		uploadManager:   uploadMgr,
		discovery:       discovery,
		chunkStore:      chunkStore,
	}

	// Set up signaling handlers
	manager.setupSignalingHandlers()

	return manager, nil
}

// setupSignalingHandlers sets up WebRTC signaling handlers
func (m *Manager) setupSignalingHandlers() {
	// Handle incoming offers
	m.signalingClient.OnOffer(func(from string, sdp *webrtc.SessionDescription) {
		utils.Info("Received offer from peer %s", utils.ShortID(from))
		m.handleOffer(from, sdp)
	})

	// Handle incoming answers
	m.signalingClient.OnAnswer(func(from string, sdp *webrtc.SessionDescription) {
		utils.Info("Received answer from peer %s", utils.ShortID(from))
		m.handleAnswer(from, sdp)
	})

	// Handle ICE candidates
	m.signalingClient.OnICE(func(from string, candidate *webrtc.ICECandidateInit) {
		m.handleICECandidate(from, candidate)
	})

	// Handle peer list responses
	m.signalingClient.OnPeerList(func(chunkID int, quality string, peers []string) {
		utils.Info("Received peer list for chunk %d: %d peers", chunkID, len(peers))
		m.discovery.HandlePeerList(chunkID, quality, peers)
	})
}

// Start starts the P2P manager
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return errors.New("manager already running")
	}

	// Connect to signaling server
	if err := m.signalingClient.Connect(); err != nil {
		return err
	}

	m.running = true
	utils.Info("P2P Manager started for peer %s in room %s", utils.ShortID(m.peerID), m.roomID)

	return nil
}

// Stop stops the P2P manager
func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return nil
	}

	m.running = false

	// Close all connections
	for _, conn := range m.connectionPool.GetAllConnections() {
		conn.Close()
	}

	// Close signaling client
	m.signalingClient.Close()

	utils.Info("P2P Manager stopped")
	return nil
}

// ConnectToPeer initiates a connection to a peer
func (m *Manager) ConnectToPeer(peerID string) error {
	// Check if already connected
	if m.connectionPool.GetConnection(peerID) != nil {
		return nil
	}

	// Create new connection
	conn, err := NewConnection(peerID)
	if err != nil {
		return err
	}

	// Set up connection handlers
	m.setupConnectionHandlers(conn)

	// Create offer
	offer, err := conn.GetPeerConnection().CreateOffer()
	if err != nil {
		conn.Close()
		return err
	}

	// Send offer via signaling
	if err := m.signalingClient.SendOffer(peerID, offer); err != nil {
		conn.Close()
		return err
	}

	// Set up ICE candidate handler
	conn.GetPeerConnection().OnICECandidate(func(candidate *webrtc.ICECandidateInit) {
		if candidate != nil {
			m.signalingClient.SendICECandidate(peerID, candidate)
		}
	})

	// Add to pool
	m.connectionPool.AddConnection(conn)

	utils.Info("Initiated connection to peer %s", utils.ShortID(peerID))
	return nil
}

// handleOffer handles incoming WebRTC offer
func (m *Manager) handleOffer(peerID string, offer *webrtc.SessionDescription) {
	// Create connection from offer
	conn, err := NewConnectionFromOffer(peerID, offer)
	if err != nil {
		utils.Error("Failed to create connection from offer: %v", err)
		return
	}

	// Set up connection handlers
	m.setupConnectionHandlers(conn)

	// Create answer
	answer, err := conn.GetPeerConnection().CreateAnswer()
	if err != nil {
		conn.Close()
		utils.Error("Failed to create answer: %v", err)
		return
	}

	// Send answer
	if err := m.signalingClient.SendAnswer(peerID, answer); err != nil {
		conn.Close()
		utils.Error("Failed to send answer: %v", err)
		return
	}

	// Set up ICE candidate handler
	conn.GetPeerConnection().OnICECandidate(func(candidate *webrtc.ICECandidateInit) {
		if candidate != nil {
			m.signalingClient.SendICECandidate(peerID, candidate)
		}
	})

	// Add to pool
	m.connectionPool.AddConnection(conn)
}

// handleAnswer handles incoming WebRTC answer
func (m *Manager) handleAnswer(peerID string, answer *webrtc.SessionDescription) {
	conn := m.connectionPool.GetConnection(peerID)
	if conn == nil {
		utils.Warn("Received answer from unknown peer %s", utils.ShortID(peerID))
		return
	}

	if err := conn.GetPeerConnection().SetRemoteDescription(*answer); err != nil {
		utils.Error("Failed to set remote description: %v", err)
		return
	}
}

// handleICECandidate handles incoming ICE candidate
func (m *Manager) handleICECandidate(peerID string, candidate *webrtc.ICECandidateInit) {
	conn := m.connectionPool.GetConnection(peerID)
	if conn == nil {
		return
	}

	if err := conn.GetPeerConnection().AddICECandidate(*candidate); err != nil {
		utils.Error("Failed to add ICE candidate: %v", err)
	}
}

// setupConnectionHandlers sets up handlers for a connection
func (m *Manager) setupConnectionHandlers(conn *Connection) {
	// Handle piece requests
	conn.OnPieceRequest(func(req *protocol.PieceRequest) {
		m.uploadManager.HandlePieceRequest(conn, req)
	})

	// Handle chunk requests
	conn.OnChunkRequest(func(req *protocol.ChunkRequest) {
		// Use new P2P chunk handler
		m.HandleChunkRequest(conn, req)
	})

	// Handle chunk responses
	conn.OnChunkResponse(func(resp *protocol.ChunkResponse) {
		m.HandleChunkResponse(conn.PeerID, resp)
	})

	// Handle connection state changes
	conn.GetPeerConnection().OnStateChange(func(state webrtc.PeerConnectionState) {
		if state == webrtc.PeerConnectionStateConnected {
			if m.onPeerConnected != nil {
				m.onPeerConnected(conn.PeerID)
			}
		} else if state == webrtc.PeerConnectionStateFailed || state == webrtc.PeerConnectionStateClosed {
			m.connectionPool.RemoveConnection(conn.PeerID)
			if m.onPeerDisconnected != nil {
				m.onPeerDisconnected(conn.PeerID)
			}
		}
	})
}

// DownloadChunk downloads a chunk using the download manager
func (m *Manager) DownloadChunk(chunkID int, quality string, chunkSize int64) (*protocol.Chunk, error) {
	// Query tracker for peers with this chunk
	if err := m.signalingClient.QueryPeers(chunkID, quality); err != nil {
		return nil, err
	}

	// Wait for peer list (with timeout)
	peerIDs, err := m.discovery.WaitForPeerList(chunkID, quality, 5*time.Second)
	if err != nil {
		return nil, err
	}

	if len(peerIDs) == 0 {
		return nil, errors.New("no peers available")
	}

	// Ensure we're connected to these peers
	for _, peerID := range peerIDs {
		if peerID == m.peerID {
			continue // Skip self
		}
		if m.connectionPool.GetConnection(peerID) == nil {
			m.ConnectToPeer(peerID)
		}
	}

	// Wait a bit for connections to establish
	time.Sleep(500 * time.Millisecond)

	// Download the chunk
	return m.downloadManager.DownloadChunk(chunkID, quality, chunkSize, peerIDs)
}

// AnnounceChunks announces available chunks to the tracker
func (m *Manager) AnnounceChunks(chunkIDs []int, qualities []string) error {
	return m.signalingClient.Announce(chunkIDs, qualities)
}

// GetStats returns manager statistics
func (m *Manager) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"peer_id":        m.peerID,
		"room_id":        m.roomID,
		"peer_count":     m.connectionPool.Count(),
		"download_stats": m.downloadManager.GetStats(),
		"upload_stats":   m.uploadManager.GetStats(),
	}
}

// OnPeerConnected sets callback for peer connection
func (m *Manager) OnPeerConnected(handler func(string)) {
	m.onPeerConnected = handler
}

// OnPeerDisconnected sets callback for peer disconnection
func (m *Manager) OnPeerDisconnected(handler func(string)) {
	m.onPeerDisconnected = handler
}

// GetPeerCount returns the number of connected peers
func (m *Manager) GetPeerCount() int {
	return m.connectionPool.Count()
}

// RequestChunk requests a chunk from a specific peer via P2P
func (m *Manager) RequestChunk(peerID string, chunkID int, quality string) (*protocol.Chunk, error) {
	// Get connection to peer
	conn := m.connectionPool.GetConnection(peerID)
	if conn == nil {
		return nil, errors.New("no connection to peer")
	}

	// Check data channel
	if conn.dataChannel == nil {
		return nil, errors.New("no data channel available")
	}

	// Create chunk request
	request := &protocol.ChunkRequest{
		ChunkID: chunkID,
		Quality: quality,
	}

	// Create message wrapper
	msg := protocol.NewMessage(protocol.MsgTypeChunkRequest, request)
	msgData, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	// Send request
	if err := conn.dataChannel.Send(msgData); err != nil {
		return nil, fmt.Errorf("failed to send chunk request: %v", err)
	}

	utils.Info("Sent chunk request to %s: chunk=%d quality=%s",
		utils.ShortID(peerID), chunkID, quality)

	// Wait for response (with timeout)
	responseChan := make(chan *protocol.Chunk, 1)

	// Set temporary message handler for this request
	requestKey := fmt.Sprintf("%s-%d-%s", peerID, chunkID, quality)
	m.mu.Lock()
	if m.pendingRequests == nil {
		m.pendingRequests = make(map[string]chan *protocol.Chunk)
	}
	m.pendingRequests[requestKey] = responseChan
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		delete(m.pendingRequests, requestKey)
		m.mu.Unlock()
	}()

	// Wait for response with timeout
	select {
	case chunk := <-responseChan:
		return chunk, nil
	case <-time.After(10 * time.Second):
		return nil, errors.New("chunk request timeout")
	}
}

// HandleChunkRequest handles incoming chunk request from a peer
func (m *Manager) HandleChunkRequest(conn *Connection, request *protocol.ChunkRequest) {
	utils.Info("Received chunk request from %s: chunk=%d quality=%s",
		utils.ShortID(conn.PeerID), request.ChunkID, request.Quality)

	// Get chunk from cache
	chunk, err := m.chunkStore.GetChunk(request.ChunkID, request.Quality)

	response := &protocol.ChunkResponse{
		ChunkID: request.ChunkID,
		Quality: request.Quality,
	}

	if err != nil {
		// Chunk not available
		utils.Warn("Chunk %d not found: %v", request.ChunkID, err)
		response.Data = nil
		response.Size = 0
	} else {
		// Send chunk data
		response.Data = chunk.Data
		response.Size = chunk.Size
		utils.Info("Sending chunk %d (%d bytes) to %s",
			request.ChunkID, len(chunk.Data), utils.ShortID(conn.PeerID))
	}

	// Send response
	msg := protocol.NewMessage(protocol.MsgTypeChunkResponse, response)
	msgData, err := json.Marshal(msg)
	if err != nil {
		utils.Error("Failed to marshal chunk response: %v", err)
		return
	}

	if conn.dataChannel != nil {
		if err := conn.dataChannel.Send(msgData); err != nil {
			utils.Error("Failed to send chunk response to %s: %v", utils.ShortID(conn.PeerID), err)
		}
	} else {
		utils.Error("No data channel available to send chunk response")
	}
}

// HandleChunkResponse handles incoming chunk response from a peer
func (m *Manager) HandleChunkResponse(peerID string, response *protocol.ChunkResponse) {
	utils.Info("Received chunk response from %s: chunk=%d size=%d",
		utils.ShortID(peerID), response.ChunkID, response.Size)

	requestKey := fmt.Sprintf("%s-%d-%s", peerID, response.ChunkID, response.Quality)

	m.mu.RLock()
	responseChan, exists := m.pendingRequests[requestKey]
	m.mu.RUnlock()

	if !exists {
		utils.Warn("Received chunk response for unknown request: %s", requestKey)
		return
	}

	if len(response.Data) == 0 {
		utils.Warn("Chunk %d not available from peer %s", response.ChunkID, utils.ShortID(peerID))
		return
	}

	// Create chunk object
	chunk := &protocol.Chunk{
		ID:      response.ChunkID,
		Quality: response.Quality,
		Data:    response.Data,
		Size:    response.Size,
	}

	// Send to waiting request
	select {
	case responseChan <- chunk:
		utils.Info("Delivered chunk %d to waiting request", response.ChunkID)
	default:
		utils.Warn("No waiting request for chunk %d", response.ChunkID)
	}
}

// GetPeersWithChunk returns list of connected peers (simplified version)
func (m *Manager) GetPeersWithChunk(chunkID int, quality string) []string {
	// For now, return all connected peers
	// In a full implementation, this would query the tracker
	conns := m.connectionPool.GetAllConnections()
	peers := make([]string, 0, len(conns))
	for _, conn := range conns {
		peers = append(peers, conn.PeerID)
	}

	utils.Info("Returning %d connected peers for chunk %d (quality: %s)",
		len(peers), chunkID, quality)

	return peers
}
