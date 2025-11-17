package protocol

import "errors"

var (
	// Chunk errors
	ErrChunkNotFound     = errors.New("chunk not found")
	ErrInvalidChunkID    = errors.New("invalid chunk ID")
	ErrInvalidQuality    = errors.New("invalid quality")
	ErrNoPieces          = errors.New("no pieces provided")
	ErrInvalidPieceIndex = errors.New("invalid piece index")
	
	// Peer errors
	ErrPeerNotFound      = errors.New("peer not found")
	ErrPeerDisconnected  = errors.New("peer disconnected")
	ErrNoPeersAvailable  = errors.New("no peers available")
	
	// Connection errors
	ErrConnectionFailed  = errors.New("connection failed")
	ErrConnectionTimeout = errors.New("connection timeout")
	ErrConnectionClosed  = errors.New("connection closed")
	
	// Message errors
	ErrInvalidMessage    = errors.New("invalid message")
	ErrMessageTimeout    = errors.New("message timeout")
	
	// WebRTC errors
	ErrWebRTCInit        = errors.New("WebRTC initialization failed")
	ErrDataChannelClosed = errors.New("data channel closed")
	ErrSDPInvalid        = errors.New("invalid SDP")
	
	// Cache errors
	ErrCacheFull         = errors.New("cache is full")
	ErrCacheCorrupted    = errors.New("cache corrupted")
	
	// Tracker errors
	ErrTrackerUnreachable = errors.New("tracker unreachable")
	ErrRoomNotFound       = errors.New("room not found")
	ErrRoomFull           = errors.New("room is full")
)
