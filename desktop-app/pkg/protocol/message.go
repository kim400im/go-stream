package protocol

import "time"

// MessageType defines P2P message types
type MessageType string

const (
	// Chunk-related messages
	MsgTypeChunkRequest  MessageType = "chunk-request"
	MsgTypeChunkResponse MessageType = "chunk-response"
	MsgTypePieceRequest  MessageType = "piece-request"
	MsgTypePieceResponse MessageType = "piece-response"
	
	// Peer management
	MsgTypePeerJoin  MessageType = "peer-join"
	MsgTypePeerLeave MessageType = "peer-leave"
	MsgTypeHeartbeat MessageType = "heartbeat"
	
	// Control messages
	MsgTypeQualityChange MessageType = "quality-change"
	MsgTypeStats         MessageType = "stats"
	MsgTypeError         MessageType = "error"
)

// Message is the base message structure
type Message struct {
	Type      MessageType `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// ChunkRequest represents a request for a complete chunk
type ChunkRequest struct {
	ChunkID int    `json:"chunk_id"`
	Quality string `json:"quality"`
}

// ChunkResponse contains chunk data
type ChunkResponse struct {
	ChunkID   int    `json:"chunk_id"`
	Quality   string `json:"quality"`
	Data      []byte `json:"data"`
	Size      int64  `json:"size"`
	Available bool   `json:"available"` // false if chunk not found
}

// PieceRequest represents a request for a chunk piece
type PieceRequest struct {
	ChunkID    int    `json:"chunk_id"`
	Quality    string `json:"quality"`
	PieceIndex int    `json:"piece_index"` // 0-3
}

// PieceResponse contains piece data
type PieceResponse struct {
	ChunkID    int    `json:"chunk_id"`
	Quality    string `json:"quality"`
	PieceIndex int    `json:"piece_index"`
	Data       []byte `json:"data"`
	Offset     int64  `json:"offset"`
	Size       int64  `json:"size"`
}

// PeerJoinMessage announces a peer joining
type PeerJoinMessage struct {
	PeerID    string   `json:"peer_id"`
	Chunks    []int    `json:"chunks"`    // Available chunk IDs
	Qualities []string `json:"qualities"` // Available qualities
}

// PeerLeaveMessage announces a peer leaving
type PeerLeaveMessage struct {
	PeerID string `json:"peer_id"`
	Reason string `json:"reason"`
}

// HeartbeatMessage keeps connection alive
type HeartbeatMessage struct {
	PeerID    string `json:"peer_id"`
	Timestamp int64  `json:"timestamp"`
}

// QualityChangeMessage requests quality change
type QualityChangeMessage struct {
	FromQuality string `json:"from_quality"`
	ToQuality   string `json:"to_quality"`
}

// StatsMessage contains peer statistics
type StatsMessage struct {
	PeerCount      int     `json:"peer_count"`
	DownloadSpeed  int64   `json:"download_speed"`  // bytes/s
	UploadSpeed    int64   `json:"upload_speed"`    // bytes/s
	BufferDuration float64 `json:"buffer_duration"` // seconds
	Latency        int64   `json:"latency"`         // milliseconds
}

// ErrorMessage represents an error
type ErrorMessage struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// NewMessage creates a new message
func NewMessage(msgType MessageType, data interface{}) *Message {
	return &Message{
		Type:      msgType,
		Timestamp: time.Now(),
		Data:      data,
	}
}

// Error codes
const (
	ErrCodeChunkNotFound     = "CHUNK_NOT_FOUND"
	ErrCodeInvalidQuality    = "INVALID_QUALITY"
	ErrCodePeerDisconnected  = "PEER_DISCONNECTED"
	ErrCodeTimeout           = "TIMEOUT"
	ErrCodeInvalidRequest    = "INVALID_REQUEST"
	ErrCodeInternalError     = "INTERNAL_ERROR"
)
