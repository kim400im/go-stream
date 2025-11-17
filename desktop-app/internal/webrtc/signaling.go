package webrtc

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v4"

	"p2p-streaming/desktop-app/pkg/protocol"
	"p2p-streaming/desktop-app/pkg/utils"
)

// SignalingClient handles WebRTC signaling with the tracker server
type SignalingClient struct {
	serverURL    string
	conn         *websocket.Conn
	peerID       string
	roomID       string
	role         string
	onOffer      func(from string, sdp *webrtc.SessionDescription)
	onAnswer     func(from string, sdp *webrtc.SessionDescription)
	onICE        func(from string, candidate *webrtc.ICECandidateInit)
	onPeerList   func(chunkID int, quality string, peers []string)
	mu           sync.RWMutex
	closed       bool
	reconnecting bool
}

// NewSignalingClient creates a new signaling client
func NewSignalingClient(serverURL, peerID, roomID, role string) *SignalingClient {
	return &SignalingClient{
		serverURL: serverURL,
		peerID:    peerID,
		roomID:    roomID,
		role:      role,
	}
}

// Connect connects to the signaling server
func (sc *SignalingClient) Connect() error {
	sc.mu.Lock()
	
	if sc.conn != nil {
		sc.mu.Unlock()
		return nil
	}
	
	utils.Info("Attempting to connect to signaling server: %s", sc.serverURL)
	
	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(sc.serverURL, nil)
	if err != nil {
		sc.mu.Unlock()
		utils.Error("WebSocket dial failed: %v", err)
		return err
	}
	
	utils.Info("WebSocket connected successfully")
	
	sc.conn = conn
	sc.closed = false
	sc.mu.Unlock()
	
	// Start read loop
	go sc.readLoop()
	
	utils.Info("Sending join message...")
	// Send join message
	if err := sc.sendJoin(); err != nil {
		utils.Error("Failed to send join message: %v", err)
		sc.mu.Lock()
		sc.conn.Close()
		sc.conn = nil
		sc.mu.Unlock()
		return err
	}
	
	utils.Info("✅ Connected to signaling server: %s", sc.serverURL)
	return nil
}

// sendJoin sends a join room message
func (sc *SignalingClient) sendJoin() error {
	msg := &protocol.SignalingMessage{
		Type:   protocol.SigTypeJoin,
		From:   sc.peerID,
		RoomID: sc.roomID,
	}

	joinData := protocol.JoinRoomMessage{
		PeerID: sc.peerID,
		RoomID: sc.roomID,
		Role:   sc.role,
	}

	utils.Info("Marshaling join data...")
	data, err := json.Marshal(joinData)
	if err != nil {
		utils.Error("Failed to marshal join data: %v", err)
		return err
	}

	msg.Data = string(data)
	utils.Info("Sending join message via WebSocket...")
	err = sc.send(msg)
	if err != nil {
		utils.Error("Failed to send join message: %v", err)
	} else {
		utils.Info("Join message sent successfully")
	}
	return err
}

// SendOffer sends an SDP offer
func (sc *SignalingClient) SendOffer(target string, sdp *webrtc.SessionDescription) error {
	sdpData := protocol.SDPOffer{
		Type: "offer",
		SDP:  sdp.SDP,
	}

	data, err := json.Marshal(sdpData)
	if err != nil {
		return err
	}

	msg := &protocol.SignalingMessage{
		Type:   protocol.SigTypeOffer,
		From:   sc.peerID,
		Target: target,
		RoomID: sc.roomID,
		Data:   string(data),
	}

	return sc.send(msg)
}

// SendAnswer sends an SDP answer
func (sc *SignalingClient) SendAnswer(target string, sdp *webrtc.SessionDescription) error {
	sdpData := protocol.SDPAnswer{
		Type: "answer",
		SDP:  sdp.SDP,
	}

	data, err := json.Marshal(sdpData)
	if err != nil {
		return err
	}

	msg := &protocol.SignalingMessage{
		Type:   protocol.SigTypeAnswer,
		From:   sc.peerID,
		Target: target,
		RoomID: sc.roomID,
		Data:   string(data),
	}

	return sc.send(msg)
}

// SendICECandidate sends an ICE candidate
func (sc *SignalingClient) SendICECandidate(target string, candidate *webrtc.ICECandidateInit) error {
	data, err := json.Marshal(candidate)
	if err != nil {
		return err
	}

	msg := &protocol.SignalingMessage{
		Type:   protocol.SigTypeICE,
		From:   sc.peerID,
		Target: target,
		RoomID: sc.roomID,
		Data:   string(data),
	}

	return sc.send(msg)
}

// Announce announces available chunks
func (sc *SignalingClient) Announce(chunkIDs []int, qualities []string) error {
	announceData := protocol.AnnounceMessage{
		PeerID:    sc.peerID,
		RoomID:    sc.roomID,
		Chunks:    make([]protocol.ChunkMetadata, 0),
		Qualities: qualities,
	}

	// Convert chunk IDs to metadata
	for _, id := range chunkIDs {
		announceData.Chunks = append(announceData.Chunks, protocol.ChunkMetadata{
			ID: id,
		})
	}

	data, err := json.Marshal(announceData)
	if err != nil {
		return err
	}

	msg := &protocol.SignalingMessage{
		Type:   protocol.SigTypeAnnounce,
		From:   sc.peerID,
		RoomID: sc.roomID,
		Data:   string(data),
	}

	return sc.send(msg)
}

// QueryPeers queries for peers with a specific chunk
func (sc *SignalingClient) QueryPeers(chunkID int, quality string) error {
	queryData := protocol.PeerQueryMessage{
		RoomID:  sc.roomID,
		ChunkID: chunkID,
		Quality: quality,
	}

	data, err := json.Marshal(queryData)
	if err != nil {
		return err
	}

	msg := &protocol.SignalingMessage{
		Type:   protocol.SigTypePeerQuery,
		From:   sc.peerID,
		RoomID: sc.roomID,
		Data:   string(data),
	}

	return sc.send(msg)
}

// send sends a message to the server
func (sc *SignalingClient) send(msg *protocol.SignalingMessage) error {
	sc.mu.RLock()
	defer sc.mu.RUnlock()

	if sc.closed || sc.conn == nil {
		return errors.New("connection closed")
	}

	return sc.conn.WriteJSON(msg)
}

// readLoop reads messages from the server
func (sc *SignalingClient) readLoop() {
	defer func() {
		sc.mu.Lock()
		if sc.conn != nil {
			sc.conn.Close()
			sc.conn = nil
		}
		sc.mu.Unlock()

		// Try to reconnect
		if !sc.closed {
			sc.reconnect()
		}
	}()

	for {
		var msg protocol.SignalingMessage
		if err := sc.conn.ReadJSON(&msg); err != nil {
			if !sc.closed {
				utils.Error("Signaling read error: %v", err)
			}
			break
		}

		sc.handleMessage(&msg)
	}
}

// handleMessage processes incoming signaling messages
func (sc *SignalingClient) handleMessage(msg *protocol.SignalingMessage) {
	switch msg.Type {
	case protocol.SigTypeOffer:
		sc.handleOffer(msg)
	case protocol.SigTypeAnswer:
		sc.handleAnswer(msg)
	case protocol.SigTypeICE:
		sc.handleICE(msg)
	case protocol.SigTypePeerList:
		sc.handlePeerList(msg)
	}
}

// handleOffer handles incoming offer
func (sc *SignalingClient) handleOffer(msg *protocol.SignalingMessage) {
	var sdpData protocol.SDPOffer
	if err := json.Unmarshal([]byte(msg.Data), &sdpData); err != nil {
		utils.Error("Invalid offer SDP: %v", err)
		return
	}

	sdp := webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  sdpData.SDP,
	}

	if sc.onOffer != nil {
		sc.onOffer(msg.From, &sdp)
	}
}

// handleAnswer handles incoming answer
func (sc *SignalingClient) handleAnswer(msg *protocol.SignalingMessage) {
	var sdpData protocol.SDPAnswer
	if err := json.Unmarshal([]byte(msg.Data), &sdpData); err != nil {
		utils.Error("Invalid answer SDP: %v", err)
		return
	}

	sdp := webrtc.SessionDescription{
		Type: webrtc.SDPTypeAnswer,
		SDP:  sdpData.SDP,
	}

	if sc.onAnswer != nil {
		sc.onAnswer(msg.From, &sdp)
	}
}

// handleICE handles incoming ICE candidate
func (sc *SignalingClient) handleICE(msg *protocol.SignalingMessage) {
	var candidate webrtc.ICECandidateInit
	if err := json.Unmarshal([]byte(msg.Data), &candidate); err != nil {
		utils.Error("Invalid ICE candidate: %v", err)
		return
	}

	if sc.onICE != nil {
		sc.onICE(msg.From, &candidate)
	}
}

// handlePeerList handles peer list response
func (sc *SignalingClient) handlePeerList(msg *protocol.SignalingMessage) {
	var peerList protocol.PeerListMessage
	if err := json.Unmarshal([]byte(msg.Data), &peerList); err != nil {
		utils.Error("Invalid peer list: %v", err)
		return
	}

	if sc.onPeerList != nil {
		sc.onPeerList(peerList.ChunkID, peerList.Quality, peerList.Peers)
	}
}

// OnOffer sets the offer callback
func (sc *SignalingClient) OnOffer(handler func(string, *webrtc.SessionDescription)) {
	sc.onOffer = handler
}

// OnAnswer sets the answer callback
func (sc *SignalingClient) OnAnswer(handler func(string, *webrtc.SessionDescription)) {
	sc.onAnswer = handler
}

// OnICE sets the ICE candidate callback
func (sc *SignalingClient) OnICE(handler func(string, *webrtc.ICECandidateInit)) {
	sc.onICE = handler
}

// OnPeerList sets the peer list callback
func (sc *SignalingClient) OnPeerList(handler func(int, string, []string)) {
	sc.onPeerList = handler
}

// reconnect attempts to reconnect to the server
func (sc *SignalingClient) reconnect() {
	sc.mu.Lock()
	if sc.reconnecting {
		sc.mu.Unlock()
		return
	}
	sc.reconnecting = true
	sc.mu.Unlock()

	utils.Info("Attempting to reconnect to signaling server...")

	for i := 0; i < 5; i++ {
		time.Sleep(time.Duration(i+1) * time.Second)

		if sc.closed {
			break
		}

		if err := sc.Connect(); err == nil {
			utils.Info("Reconnected to signaling server")
			sc.mu.Lock()
			sc.reconnecting = false
			sc.mu.Unlock()
			return
		}
	}

	sc.mu.Lock()
	sc.reconnecting = false
	sc.mu.Unlock()

	utils.Error("Failed to reconnect to signaling server")
}

// Close closes the signaling client
func (sc *SignalingClient) Close() error {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	if sc.closed {
		return nil
	}

	sc.closed = true

	if sc.conn != nil {
		// Send leave message
		leaveMsg := &protocol.SignalingMessage{
			Type:   protocol.SigTypeLeave,
			From:   sc.peerID,
			RoomID: sc.roomID,
		}
		sc.conn.WriteJSON(leaveMsg)

		sc.conn.Close()
		sc.conn = nil
	}

	utils.Info("Closed signaling client")
	return nil
}
