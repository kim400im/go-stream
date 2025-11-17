package protocol

// SignalingMessageType defines WebRTC signaling message types
type SignalingMessageType string

const (
	SigTypeOffer     SignalingMessageType = "offer"
	SigTypeAnswer    SignalingMessageType = "answer"
	SigTypeICE       SignalingMessageType = "ice"
	SigTypeJoin      SignalingMessageType = "join"
	SigTypeLeave     SignalingMessageType = "leave"
	SigTypeAnnounce  SignalingMessageType = "announce"
	SigTypePeerQuery SignalingMessageType = "peer-query"
	SigTypePeerList  SignalingMessageType = "peer-list"
)

// SignalingMessage represents WebRTC signaling messages
type SignalingMessage struct {
	Type   SignalingMessageType `json:"type"`
	From   string               `json:"from"`           // Sender peer ID
	Target string               `json:"target"`         // Receiver peer ID (empty for broadcast)
	RoomID string               `json:"room_id"`        // Stream room ID
	Data   string               `json:"data,omitempty"` // SDP or ICE candidate JSON
}

// JoinRoomMessage is sent when joining a stream room
type JoinRoomMessage struct {
	PeerID string `json:"peer_id"`
	RoomID string `json:"room_id"`
	Role   string `json:"role"` // "streamer" or "viewer"
}

// LeaveRoomMessage is sent when leaving a room
type LeaveRoomMessage struct {
	PeerID string `json:"peer_id"`
	RoomID string `json:"room_id"`
}

// AnnounceMessage announces chunk availability
type AnnounceMessage struct {
	PeerID     string          `json:"peer_id"`
	RoomID     string          `json:"room_id"`
	Chunks     []ChunkMetadata `json:"chunks"`     // Available chunks
	Qualities  []string        `json:"qualities"`  // Available qualities
}

// PeerQueryMessage queries for peers with specific chunk
type PeerQueryMessage struct {
	RoomID  string `json:"room_id"`
	ChunkID int    `json:"chunk_id"`
	Quality string `json:"quality"`
}

// PeerListMessage returns peers with requested chunk
type PeerListMessage struct {
	ChunkID int      `json:"chunk_id"`
	Quality string   `json:"quality"`
	Peers   []string `json:"peers"` // Peer IDs
}

// SDPOffer represents WebRTC SDP offer
type SDPOffer struct {
	Type string `json:"type"` // "offer"
	SDP  string `json:"sdp"`
}

// SDPAnswer represents WebRTC SDP answer
type SDPAnswer struct {
	Type string `json:"type"` // "answer"
	SDP  string `json:"sdp"`
}

// ICECandidate represents WebRTC ICE candidate
type ICECandidate struct {
	Candidate     string `json:"candidate"`
	SDPMid        string `json:"sdpMid"`
	SDPMLineIndex int    `json:"sdpMLineIndex"`
}

// NewSignalingMessage creates a new signaling message
func NewSignalingMessage(msgType SignalingMessageType, from, target, roomID, data string) *SignalingMessage {
	return &SignalingMessage{
		Type:   msgType,
		From:   from,
		Target: target,
		RoomID: roomID,
		Data:   data,
	}
}

// Peer roles
const (
	RoleStreamer = "streamer"
	RoleViewer   = "viewer"
)
