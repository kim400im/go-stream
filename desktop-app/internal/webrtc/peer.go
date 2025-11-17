package webrtc

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/pion/webrtc/v4"
	"p2p-streaming/desktop-app/pkg/utils"
)

var (
	ErrPeerClosed    = errors.New("peer connection is closed")
	ErrNoDataChannel = errors.New("data channel not available")
)

// PeerConnection wraps a WebRTC peer connection
type PeerConnection struct {
	ID             string
	pc             *webrtc.PeerConnection
	dataChannels   map[string]*DataChannel
	api            *webrtc.API
	mu             sync.RWMutex
	onICECandidate func(candidate *webrtc.ICECandidateInit)
	onDataChannel  func(dc *DataChannel)
	onStateChange  func(state webrtc.PeerConnectionState)
	closed         bool
}

// NewPeerConnection creates a new peer connection
func NewPeerConnection(peerID string) (*PeerConnection, error) {
	api := CreateAPI()
	config := CreatePeerConnectionConfig()

	pc, err := api.NewPeerConnection(config)
	if err != nil {
		return nil, err
	}

	peer := &PeerConnection{
		ID:           peerID,
		pc:           pc,
		dataChannels: make(map[string]*DataChannel),
		api:          api,
	}

	// Set up event handlers
	peer.setupHandlers()

	utils.Info("Created peer connection for %s", peerID)
	return peer, nil
}

// setupHandlers sets up WebRTC event handlers
func (p *PeerConnection) setupHandlers() {
	// ICE candidate handler
	p.pc.OnICECandidate(func(candidate *webrtc.ICECandidate) {
		if candidate == nil {
			return
		}

		candidateInit := candidate.ToJSON()
		if p.onICECandidate != nil {
			p.onICECandidate(&candidateInit)
		}
	})

	// Connection state change handler
	p.pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		utils.Info("Peer %s connection state: %s", p.ID, state.String())

		if p.onStateChange != nil {
			p.onStateChange(state)
		}

		// Handle closed state
		if state == webrtc.PeerConnectionStateClosed ||
			state == webrtc.PeerConnectionStateFailed {
			p.handleClosed()
		}
	})

	// Data channel handler (for receiving data channels)
	p.pc.OnDataChannel(func(dc *webrtc.DataChannel) {
		utils.Info("Received data channel: %s", dc.Label())

		dataChannel := NewDataChannel(dc)
		p.addDataChannel(dataChannel)

		if p.onDataChannel != nil {
			p.onDataChannel(dataChannel)
		}
	})
}

// CreateDataChannel creates a new data channel
func (p *PeerConnection) CreateDataChannel(label string) (*DataChannel, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil, ErrPeerClosed
	}

	config := DataChannelConfig()
	dc, err := p.pc.CreateDataChannel(label, config)
	if err != nil {
		return nil, err
	}

	dataChannel := NewDataChannel(dc)
	p.dataChannels[label] = dataChannel

	utils.Info("Created data channel: %s", label)
	return dataChannel, nil
}

// CreateOffer creates an SDP offer
func (p *PeerConnection) CreateOffer() (*webrtc.SessionDescription, error) {
	if p.closed {
		return nil, ErrPeerClosed
	}

	offer, err := p.pc.CreateOffer(nil)
	if err != nil {
		return nil, err
	}

	if err := p.pc.SetLocalDescription(offer); err != nil {
		return nil, err
	}

	utils.Debug("Created offer for peer %s", p.ID)
	return &offer, nil
}

// CreateAnswer creates an SDP answer
func (p *PeerConnection) CreateAnswer() (*webrtc.SessionDescription, error) {
	if p.closed {
		return nil, ErrPeerClosed
	}

	answer, err := p.pc.CreateAnswer(nil)
	if err != nil {
		return nil, err
	}

	if err := p.pc.SetLocalDescription(answer); err != nil {
		return nil, err
	}

	utils.Debug("Created answer for peer %s", p.ID)
	return &answer, nil
}

// SetRemoteDescription sets the remote SDP
func (p *PeerConnection) SetRemoteDescription(sdp webrtc.SessionDescription) error {
	if p.closed {
		return ErrPeerClosed
	}

	return p.pc.SetRemoteDescription(sdp)
}

// AddICECandidate adds an ICE candidate
func (p *PeerConnection) AddICECandidate(candidate webrtc.ICECandidateInit) error {
	if p.closed {
		return ErrPeerClosed
	}

	return p.pc.AddICECandidate(candidate)
}

// GetDataChannel retrieves a data channel by label
func (p *PeerConnection) GetDataChannel(label string) (*DataChannel, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	dc, exists := p.dataChannels[label]
	if !exists {
		return nil, ErrNoDataChannel
	}

	return dc, nil
}

// addDataChannel adds a data channel to the map
func (p *PeerConnection) addDataChannel(dc *DataChannel) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.dataChannels[dc.Label()] = dc
}

// OnICECandidate sets the ICE candidate callback
func (p *PeerConnection) OnICECandidate(handler func(*webrtc.ICECandidateInit)) {
	p.onICECandidate = handler
}

// OnDataChannel sets the data channel callback
func (p *PeerConnection) OnDataChannel(handler func(*DataChannel)) {
	p.onDataChannel = handler
}

// OnStateChange sets the state change callback
func (p *PeerConnection) OnStateChange(handler func(webrtc.PeerConnectionState)) {
	p.onStateChange = handler
}

// Close closes the peer connection
func (p *PeerConnection) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil
	}

	p.closed = true

	// Close all data channels
	for _, dc := range p.dataChannels {
		dc.Close()
	}

	// Close peer connection
	if p.pc != nil {
		return p.pc.Close()
	}

	utils.Info("Closed peer connection for %s", p.ID)
	return nil
}

// handleClosed handles peer connection closed state
func (p *PeerConnection) handleClosed() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.closed = true

	// Close all data channels
	for _, dc := range p.dataChannels {
		dc.Close()
	}
}

// State returns the current connection state
func (p *PeerConnection) State() webrtc.PeerConnectionState {
	return p.pc.ConnectionState()
}

// IsClosed returns whether the connection is closed
func (p *PeerConnection) IsClosed() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.closed
}

// GetStats returns connection statistics
func (p *PeerConnection) GetStats() (webrtc.StatsReport, error) {
	return p.pc.GetStats(), nil
}

// WaitUntilConnected waits for the peer connection to be connected
func (p *PeerConnection) WaitUntilConnected(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		state := p.State()
		if state == webrtc.PeerConnectionStateConnected {
			return nil
		}
		if state == webrtc.PeerConnectionStateFailed ||
			state == webrtc.PeerConnectionStateClosed {
			return errors.New("connection failed")
		}
		time.Sleep(100 * time.Millisecond)
	}

	return errors.New("connection timeout")
}

// SDPToJSON converts SDP to JSON string
func SDPToJSON(sdp *webrtc.SessionDescription) (string, error) {
	data, err := json.Marshal(sdp)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// SDPFromJSON converts JSON string to SDP
func SDPFromJSON(jsonStr string) (*webrtc.SessionDescription, error) {
	var sdp webrtc.SessionDescription
	if err := json.Unmarshal([]byte(jsonStr), &sdp); err != nil {
		return nil, err
	}
	return &sdp, nil
}
