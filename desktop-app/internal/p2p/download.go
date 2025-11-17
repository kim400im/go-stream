package p2p

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"p2p-streaming/desktop-app/pkg/protocol"
	"p2p-streaming/desktop-app/pkg/utils"
)

var (
	ErrNoPeersAvailable = errors.New("no peers available")
	ErrDownloadFailed   = errors.New("download failed")
	ErrDownloadTimeout  = errors.New("download timeout")
)

// DownloadManager manages parallel chunk downloads
type DownloadManager struct {
	connectionPool *ConnectionPool
	maxConcurrent  int
	pieceTimeout   time.Duration
	chunkTimeout   time.Duration
}

// NewDownloadManager creates a new download manager
func NewDownloadManager(pool *ConnectionPool, maxConcurrent int) *DownloadManager {
	return &DownloadManager{
		connectionPool: pool,
		maxConcurrent:  maxConcurrent,
		pieceTimeout:   10 * time.Second,
		chunkTimeout:   30 * time.Second,
	}
}

// DownloadChunk downloads a chunk using parallel downloads from multiple peers
// This is the CORE parallel download logic! ⭐
func (dm *DownloadManager) DownloadChunk(chunkID int, quality string, chunkSize int64, peerIDs []string) (*protocol.Chunk, error) {
	if len(peerIDs) == 0 {
		return nil, ErrNoPeersAvailable
	}
	
	utils.Info("Starting parallel download: chunk %d quality %s from %d peers", chunkID, quality, len(peerIDs))
	startTime := time.Now()
	
	// Split chunk into 4 pieces for parallel download
	pieces := protocol.SplitChunk(chunkID, quality, chunkSize)
	
	// Download all pieces in parallel
	downloadedPieces, err := dm.downloadPiecesParallel(pieces, peerIDs)
	if err != nil {
		return nil, err
	}
	
	// Assemble pieces into complete chunk
	chunk, err := protocol.AssemblePieces(downloadedPieces)
	if err != nil {
		return nil, err
	}
	
	duration := time.Since(startTime)
	speed := float64(chunkSize) / duration.Seconds() / 1024 / 1024 // MB/s
	
	utils.Info("✅ Downloaded chunk %d (%s) in %.2fs (%.2f MB/s) using %d peers",
		chunkID, utils.FormatBytes(chunkSize), duration.Seconds(), speed, len(peerIDs))
	
	return chunk, nil
}

// downloadPiecesParallel downloads multiple pieces in parallel
func (dm *DownloadManager) downloadPiecesParallel(pieces []protocol.PieceInfo, peerIDs []string) ([]protocol.Piece, error) {
	numPieces := len(pieces)
	results := make([]protocol.Piece, numPieces)
	errors := make([]error, numPieces)
	
	var wg sync.WaitGroup
	sem := make(chan struct{}, dm.maxConcurrent)
	
	// Download each piece in a separate goroutine
	for i, pieceInfo := range pieces {
		wg.Add(1)
		
		go func(index int, info protocol.PieceInfo) {
			defer wg.Done()
			
			// Limit concurrent downloads
			sem <- struct{}{}
			defer func() { <-sem }()
			
			// Select peer for this piece (round-robin)
			peerID := peerIDs[index%len(peerIDs)]
			
			// Download the piece
			piece, err := dm.downloadPiece(info, peerID)
			if err != nil {
				// Try fallback peers
				for j, fallbackPeerID := range peerIDs {
					if j%len(peerIDs) == index%len(peerIDs) {
						continue // Skip the peer we already tried
					}
					
					piece, err = dm.downloadPiece(info, fallbackPeerID)
					if err == nil {
						break
					}
				}
			}
			
			if err != nil {
				utils.Error("Failed to download piece %d from any peer: %v", index, err)
				errors[index] = err
			} else {
				results[index] = *piece
			}
		}(i, pieceInfo)
	}
	
	// Wait for all downloads to complete
	wg.Wait()
	
	// Check for errors
	for i, err := range errors {
		if err != nil {
			return nil, fmt.Errorf("piece %d download failed: %v", i, err)
		}
	}
	
	return results, nil
}

// downloadPiece downloads a single piece from a peer
func (dm *DownloadManager) downloadPiece(pieceInfo protocol.PieceInfo, peerID string) (*protocol.Piece, error) {
	// Get connection to peer
	conn := dm.connectionPool.GetConnection(peerID)
	if conn == nil {
		return nil, fmt.Errorf("no connection to peer %s", utils.ShortID(peerID))
	}
	
	// Wait until connection is ready
	if err := conn.WaitUntilReady(5 * time.Second); err != nil {
		return nil, err
	}
	
	utils.Debug("Requesting piece %d of chunk %d from peer %s",
		pieceInfo.PieceIndex, pieceInfo.ChunkID, utils.ShortID(peerID))
	
	// Request the piece
	resp, err := conn.RequestPiece(
		pieceInfo.ChunkID,
		pieceInfo.PieceIndex,
		pieceInfo.Quality,
		dm.pieceTimeout,
	)
	if err != nil {
		return nil, err
	}
	
	// Construct piece
	piece := &protocol.Piece{
		Info: pieceInfo,
		Data: resp.Data,
	}
	
	utils.Debug("✓ Received piece %d (%s) from peer %s",
		pieceInfo.PieceIndex, utils.FormatBytes(int64(len(resp.Data))), utils.ShortID(peerID))
	
	return piece, nil
}

// DownloadChunkSequential downloads a chunk sequentially (for comparison)
func (dm *DownloadManager) DownloadChunkSequential(chunkID int, quality string, peerID string) (*protocol.Chunk, error) {
	utils.Info("Starting sequential download: chunk %d quality %s from peer %s",
		chunkID, quality, utils.ShortID(peerID))
	
	conn := dm.connectionPool.GetConnection(peerID)
	if conn == nil {
		return nil, ErrNoPeersAvailable
	}
	
	// Wait until ready
	if err := conn.WaitUntilReady(5 * time.Second); err != nil {
		return nil, err
	}
	
	startTime := time.Now()
	
	// Request complete chunk (this would be implemented similarly to piece request)
	// For now, we'll download all pieces sequentially
	
	// Assume chunk size (in production, this would come from metadata)
	chunkSize := int64(5 * 1024 * 1024) // 5MB
	pieces := protocol.SplitChunk(chunkID, quality, chunkSize)
	
	downloadedPieces := make([]protocol.Piece, len(pieces))
	
	for i, pieceInfo := range pieces {
		piece, err := dm.downloadPiece(pieceInfo, peerID)
		if err != nil {
			return nil, err
		}
		downloadedPieces[i] = *piece
	}
	
	chunk, err := protocol.AssemblePieces(downloadedPieces)
	if err != nil {
		return nil, err
	}
	
	duration := time.Since(startTime)
	speed := float64(chunkSize) / duration.Seconds() / 1024 / 1024 // MB/s
	
	utils.Info("Downloaded chunk %d sequentially in %.2fs (%.2f MB/s)",
		chunkID, duration.Seconds(), speed)
	
	return chunk, nil
}

// SetPieceTimeout sets the timeout for piece downloads
func (dm *DownloadManager) SetPieceTimeout(timeout time.Duration) {
	dm.pieceTimeout = timeout
}

// SetChunkTimeout sets the timeout for chunk downloads
func (dm *DownloadManager) SetChunkTimeout(timeout time.Duration) {
	dm.chunkTimeout = timeout
}

// GetStats returns download statistics
func (dm *DownloadManager) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"max_concurrent":  dm.maxConcurrent,
		"piece_timeout":   dm.pieceTimeout.Seconds(),
		"chunk_timeout":   dm.chunkTimeout.Seconds(),
		"active_downloads": 0, // Would track active downloads
	}
}
