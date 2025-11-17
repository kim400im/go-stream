package p2p

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	pionwebrtc "github.com/pion/webrtc/v4"
	"p2p-streaming/desktop-app/internal/webrtc"
	"p2p-streaming/desktop-app/pkg/protocol"
	"p2p-streaming/desktop-app/pkg/utils"
)

// Connection represents a P2P connection to another peer
type Connection struct {
	PeerID          string
	pc              *webrtc.PeerConnection
	dataChannel     *webrtc.DataChannel
	pendingRequests map[string]chan *protocol.PieceResponse
	mu              sync.RWMutex
	onChunkRequest  func(*protocol.ChunkRequest)
	onChunkResponse func(*protocol.ChunkResponse)
	onPieceRequest  func(*protocol.PieceRequest)
	closed          bool
}

// NewConnection creates a new P2P connection
func NewConnection(peerID string) (*Connection, error) {
	pc, err := webrtc.NewPeerConnection(peerID)
	if err != nil {
		return nil, err
	}

	conn := &Connection{
		PeerID:          peerID,
		pc:              pc,
		pendingRequests: make(map[string]chan *protocol.PieceResponse),
	}

	// Create data channel
	dc, err := pc.CreateDataChannel("chunks")
	if err != nil {
		pc.Close()
		return nil, err
	}

	conn.dataChannel = dc
	conn.setupDataChannel()

	return conn, nil
}

// NewConnectionFromOffer creates a connection from an offer
func NewConnectionFromOffer(peerID string, offer *pionwebrtc.SessionDescription) (*Connection, error) {
	conn, err := NewConnection(peerID)
	if err != nil {
		return nil, err
	}

	// Set remote description
	if err := conn.pc.SetRemoteDescription(*offer); err != nil {
		conn.Close()
		return nil, err
	}

	// Create answer
	_, err = conn.pc.CreateAnswer()
	if err != nil {
		conn.Close()
		return nil, err
	}

	return conn, nil
}

// setupDataChannel sets up data channel handlers
func (c *Connection) setupDataChannel() {
	c.dataChannel.OnMessage(func(data []byte) {
		c.handleMessage(data)
	})

	c.dataChannel.OnOpen(func() {
		utils.Info("Data channel opened with peer %s", utils.ShortID(c.PeerID))
	})

	c.dataChannel.OnClose(func() {
		utils.Info("Data channel closed with peer %s", utils.ShortID(c.PeerID))
		c.handleClosed()
	})
}

// handleMessage processes incoming messages
func (c *Connection) handleMessage(data []byte) {
	var msg protocol.Message
	if err := json.Unmarshal(data, &msg); err != nil {
		utils.Error("Invalid message from peer %s: %v", utils.ShortID(c.PeerID), err)
		return
	}

	switch msg.Type {
	case protocol.MsgTypeChunkRequest:
		c.handleChunkRequest(&msg)
	case protocol.MsgTypePieceRequest:
		c.handlePieceRequest(&msg)
	case protocol.MsgTypePieceResponse:
		c.handlePieceResponse(&msg)
	case protocol.MsgTypeChunkResponse:
		c.handleChunkResponse(&msg)
	}
}

// handleChunkRequest handles chunk request messages
func (c *Connection) handleChunkRequest(msg *protocol.Message) {
	var req protocol.ChunkRequest
	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &req); err != nil {
		return
	}

	if c.onChunkRequest != nil {
		c.onChunkRequest(&req)
	}
}

// handlePieceRequest handles piece request messages
func (c *Connection) handlePieceRequest(msg *protocol.Message) {
	var req protocol.PieceRequest
	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &req); err != nil {
		return
	}

	if c.onPieceRequest != nil {
		c.onPieceRequest(&req)
	}
}

// handlePieceResponse handles piece response messages
func (c *Connection) handlePieceResponse(msg *protocol.Message) {
	var resp protocol.PieceResponse
	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &resp); err != nil {
		return
	}

	// Find pending request
	requestKey := c.getPieceRequestKey(resp.ChunkID, resp.PieceIndex)

	c.mu.Lock()
	ch, exists := c.pendingRequests[requestKey]
	if exists {
		delete(c.pendingRequests, requestKey)
	}
	c.mu.Unlock()

	if exists {
		select {
		case ch <- &resp:
		default:
		}
	}
}

// handleChunkResponse handles chunk response messages
func (c *Connection) handleChunkResponse(msg *protocol.Message) {
	var resp protocol.ChunkResponse
	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &resp); err != nil {
		utils.Error("Failed to parse chunk response: %v", err)
		return
	}

	if c.onChunkResponse != nil {
		c.onChunkResponse(&resp)
	}
}

// RequestPiece requests a piece from the peer
func (c *Connection) RequestPiece(chunkID, pieceIndex int, quality string, timeout time.Duration) (*protocol.PieceResponse, error) {
	if c.IsClosed() || !c.dataChannel.IsOpen() {
		return nil, errors.New("connection not ready")
	}

	// Create request
	req := protocol.PieceRequest{
		ChunkID:    chunkID,
		Quality:    quality,
		PieceIndex: pieceIndex,
	}

	// Create response channel
	respChan := make(chan *protocol.PieceResponse, 1)
	requestKey := c.getPieceRequestKey(chunkID, pieceIndex)

	c.mu.Lock()
	c.pendingRequests[requestKey] = respChan
	c.mu.Unlock()

	// Send request
	msg := protocol.NewMessage(protocol.MsgTypePieceRequest, req)
	if err := c.dataChannel.SendJSON(msg); err != nil {
		c.mu.Lock()
		delete(c.pendingRequests, requestKey)
		c.mu.Unlock()
		return nil, err
	}

	// Wait for response
	select {
	case resp := <-respChan:
		return resp, nil
	case <-time.After(timeout):
		c.mu.Lock()
		delete(c.pendingRequests, requestKey)
		c.mu.Unlock()
		return nil, errors.New("request timeout")
	}
}

// SendPieceResponse sends a piece response
func (c *Connection) SendPieceResponse(resp *protocol.PieceResponse) error {
	if c.IsClosed() || !c.dataChannel.IsOpen() {
		return errors.New("connection not ready")
	}

	msg := protocol.NewMessage(protocol.MsgTypePieceResponse, resp)
	return c.dataChannel.SendJSON(msg)
}

// OnChunkRequest sets the chunk request handler
func (c *Connection) OnChunkRequest(handler func(*protocol.ChunkRequest)) {
	c.onChunkRequest = handler
}

// OnChunkResponse sets the chunk response handler
func (c *Connection) OnChunkResponse(handler func(*protocol.ChunkResponse)) {
	c.onChunkResponse = handler
}

// OnPieceRequest sets the piece request handler
func (c *Connection) OnPieceRequest(handler func(*protocol.PieceRequest)) {
	c.onPieceRequest = handler
}

// GetPeerConnection returns the underlying peer connection
func (c *Connection) GetPeerConnection() *webrtc.PeerConnection {
	return c.pc
}

// GetDataChannel returns the data channel
func (c *Connection) GetDataChannel() *webrtc.DataChannel {
	return c.dataChannel
}

// getPieceRequestKey generates a unique key for piece requests
func (c *Connection) getPieceRequestKey(chunkID, pieceIndex int) string {
	return string(chunkID) + "-" + string(pieceIndex)
}

// IsClosed returns whether the connection is closed
func (c *Connection) IsClosed() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.closed
}

// handleClosed handles connection closed
func (c *Connection) handleClosed() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.closed = true

	// Cancel all pending requests
	for key, ch := range c.pendingRequests {
		close(ch)
		delete(c.pendingRequests, key)
	}
}

// Close closes the connection
func (c *Connection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}

	c.closed = true

	// Close data channel
	if c.dataChannel != nil {
		c.dataChannel.Close()
	}

	// Close peer connection
	if c.pc != nil {
		c.pc.Close()
	}

	// Cancel all pending requests
	for key, ch := range c.pendingRequests {
		close(ch)
		delete(c.pendingRequests, key)
	}

	utils.Info("Closed connection to peer %s", utils.ShortID(c.PeerID))
	return nil
}

// WaitUntilReady waits for the connection to be ready
func (c *Connection) WaitUntilReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		if c.dataChannel.IsOpen() {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	return errors.New("connection timeout")
}
