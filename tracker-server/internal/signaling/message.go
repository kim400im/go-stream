package signaling

import "encoding/json"

// MessageType defines signaling message types
type MessageType string

const (
	TypeOffer     MessageType = "offer"
	TypeAnswer    MessageType = "answer"
	TypeICE       MessageType = "ice"
	TypeJoin      MessageType = "join"
	TypeLeave     MessageType = "leave"
	TypeAnnounce  MessageType = "announce"
	TypeQuery     MessageType = "peer-query"
	TypePeerList  MessageType = "peer-list"
	TypeHeartbeat MessageType = "heartbeat"
	TypeError     MessageType = "error"
)

// Message represents a WebSocket message
type Message struct {
	Type   MessageType     `json:"type"`
	From   string          `json:"from,omitempty"`
	Target string          `json:"target,omitempty"`
	RoomID string          `json:"room_id,omitempty"`
	Data   json.RawMessage `json:"data,omitempty"`
}

// JoinMessage is sent when joining a room
type JoinMessage struct {
	PeerID string `json:"peer_id"`
	RoomID string `json:"room_id"`
	Role   string `json:"role"` // "streamer" or "viewer"
}

// LeaveMessage is sent when leaving a room
type LeaveMessage struct {
	PeerID string `json:"peer_id"`
	RoomID string `json:"room_id"`
}

// AnnounceMessage announces chunk availability
type AnnounceMessage struct {
	PeerID    string   `json:"peer_id"`
	RoomID    string   `json:"room_id"`
	ChunkIDs  []int    `json:"chunk_ids"`
	Qualities []string `json:"qualities"`
}

// QueryMessage queries for peers with chunk
type QueryMessage struct {
	RoomID  string `json:"room_id"`
	ChunkID int    `json:"chunk_id"`
	Quality string `json:"quality"`
}

// PeerListMessage returns peers with chunk
type PeerListMessage struct {
	ChunkID int      `json:"chunk_id"`
	Quality string   `json:"quality"`
	Peers   []string `json:"peers"`
}

// HeartbeatMessage keeps connection alive
type HeartbeatMessage struct {
	PeerID    string `json:"peer_id"`
	Timestamp int64  `json:"timestamp"`
}

// ErrorMessage represents an error
type ErrorMessage struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SDPData holds SDP offer/answer
type SDPData struct {
	Type string `json:"type"` // "offer" or "answer"
	SDP  string `json:"sdp"`
}

// ICEData holds ICE candidate
type ICEData struct {
	Candidate     string `json:"candidate"`
	SDPMid        string `json:"sdpMid"`
	SDPMLineIndex int    `json:"sdpMLineIndex"`
}

// NewMessage creates a new message
func NewMessage(msgType MessageType) *Message {
	return &Message{
		Type: msgType,
	}
}

// SetData sets message data
func (m *Message) SetData(data interface{}) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	m.Data = bytes
	return nil
}

// GetData unmarshals message data
func (m *Message) GetData(target interface{}) error {
	return json.Unmarshal(m.Data, target)
}
