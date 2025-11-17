package p2p

import (
	"sync"
	"sync/atomic"

	"p2p-streaming/desktop-app/pkg/protocol"
	"p2p-streaming/desktop-app/pkg/utils"
)

// UploadManager manages chunk uploads to other peers
type UploadManager struct {
	chunkStore    ChunkStore
	uploadSpeed   int64 // bytes/s (atomic)
	totalUploaded int64 // total bytes uploaded (atomic)
	activeUploads int32 // number of active uploads (atomic)
	maxConcurrent int
	mu            sync.RWMutex
}

// ChunkStore interface for accessing stored chunks
type ChunkStore interface {
	GetChunk(chunkID int, quality string) (*protocol.Chunk, error)
	GetPiece(chunkID int, quality string, pieceIndex int) (*protocol.Piece, error)
	HasChunk(chunkID int, quality string) bool
}

// NewUploadManager creates a new upload manager
func NewUploadManager(store ChunkStore, maxConcurrent int) *UploadManager {
	return &UploadManager{
		chunkStore:    store,
		maxConcurrent: maxConcurrent,
	}
}

// HandlePieceRequest handles a piece request from a peer
func (um *UploadManager) HandlePieceRequest(conn *Connection, req *protocol.PieceRequest) {
	// Check concurrent uploads
	active := atomic.LoadInt32(&um.activeUploads)
	if int(active) >= um.maxConcurrent {
		utils.Warn("Upload limit reached, rejecting request from peer %s", utils.ShortID(conn.PeerID))
		um.sendErrorResponse(conn, req, "upload limit reached")
		return
	}

	atomic.AddInt32(&um.activeUploads, 1)
	defer atomic.AddInt32(&um.activeUploads, -1)

	// Get the piece from storage
	piece, err := um.chunkStore.GetPiece(req.ChunkID, req.Quality, req.PieceIndex)
	if err != nil {
		utils.Error("Failed to get piece for upload: %v", err)
		um.sendErrorResponse(conn, req, "piece not found")
		return
	}

	// Send the piece
	resp := &protocol.PieceResponse{
		ChunkID:    req.ChunkID,
		Quality:    req.Quality,
		PieceIndex: req.PieceIndex,
		Data:       piece.Data,
		Offset:     piece.Info.Offset,
		Size:       piece.Info.Size,
	}

	if err := conn.SendPieceResponse(resp); err != nil {
		utils.Error("Failed to send piece to peer %s: %v", utils.ShortID(conn.PeerID), err)
		return
	}

	// Update statistics
	atomic.AddInt64(&um.totalUploaded, int64(len(piece.Data)))

	utils.Debug("Uploaded piece %d of chunk %d (%s) to peer %s",
		req.PieceIndex, req.ChunkID, utils.FormatBytes(int64(len(piece.Data))), utils.ShortID(conn.PeerID))
}

// HandleChunkRequest handles a complete chunk request
func (um *UploadManager) HandleChunkRequest(conn *Connection, req *protocol.ChunkRequest) {
	// Check if we have the chunk
	if !um.chunkStore.HasChunk(req.ChunkID, req.Quality) {
		um.sendChunkErrorResponse(conn, req, "chunk not found")
		return
	}

	// Get the chunk
	chunk, err := um.chunkStore.GetChunk(req.ChunkID, req.Quality)
	if err != nil {
		utils.Error("Failed to get chunk for upload: %v", err)
		um.sendChunkErrorResponse(conn, req, "failed to retrieve chunk")
		return
	}

	// Send chunk response
	resp := &protocol.ChunkResponse{
		ChunkID: req.ChunkID,
		Quality: req.Quality,
		Data:    chunk.Data,
		Size:    chunk.Size,
	}

	msg := protocol.NewMessage(protocol.MsgTypeChunkResponse, resp)
	if err := conn.GetDataChannel().SendJSON(msg); err != nil {
		utils.Error("Failed to send chunk to peer %s: %v", utils.ShortID(conn.PeerID), err)
		return
	}

	atomic.AddInt64(&um.totalUploaded, chunk.Size)

	utils.Info("Uploaded chunk %d (%s) to peer %s",
		req.ChunkID, utils.FormatBytes(chunk.Size), utils.ShortID(conn.PeerID))
}

// sendErrorResponse sends an error response for piece request
func (um *UploadManager) sendErrorResponse(conn *Connection, req *protocol.PieceRequest, errMsg string) {
	resp := &protocol.PieceResponse{
		ChunkID:    req.ChunkID,
		Quality:    req.Quality,
		PieceIndex: req.PieceIndex,
		Data:       nil,
	}
	conn.SendPieceResponse(resp)
}

// sendChunkErrorResponse sends an error response for chunk request
func (um *UploadManager) sendChunkErrorResponse(conn *Connection, req *protocol.ChunkRequest, errMsg string) {
	resp := &protocol.ChunkResponse{
		ChunkID: req.ChunkID,
		Quality: req.Quality,
		Data:    nil,
		Size:    0,
	}
	msg := protocol.NewMessage(protocol.MsgTypeChunkResponse, resp)
	conn.GetDataChannel().SendJSON(msg)
}

// GetStats returns upload statistics
func (um *UploadManager) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"total_uploaded": atomic.LoadInt64(&um.totalUploaded),
		"active_uploads": atomic.LoadInt32(&um.activeUploads),
		"max_concurrent": um.maxConcurrent,
		"upload_speed":   atomic.LoadInt64(&um.uploadSpeed),
	}
}

// GetUploadSpeed returns current upload speed in bytes/s
func (um *UploadManager) GetUploadSpeed() int64 {
	return atomic.LoadInt64(&um.uploadSpeed)
}

// GetTotalUploaded returns total bytes uploaded
func (um *UploadManager) GetTotalUploaded() int64 {
	return atomic.LoadInt64(&um.totalUploaded)
}

// SetUploadSpeed sets the current upload speed (for monitoring)
func (um *UploadManager) SetUploadSpeed(speed int64) {
	atomic.StoreInt64(&um.uploadSpeed, speed)
}
