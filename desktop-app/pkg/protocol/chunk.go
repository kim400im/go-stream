package protocol

import "time"

// Chunk represents a video chunk
type Chunk struct {
	ID       int       `json:"id"`        // Chunk number
	Quality  string    `json:"quality"`   // "1080p", "720p", "480p"
	Data     []byte    `json:"data"`      // Actual video data
	Duration float64   `json:"duration"`  // Duration in seconds
	Size     int64     `json:"size"`      // Size in bytes
	Timestamp time.Time `json:"timestamp"` // Creation time
}

// ChunkMetadata represents chunk information without data
type ChunkMetadata struct {
	ID        int       `json:"id"`
	Quality   string    `json:"quality"`
	Size      int64     `json:"size"`
	Duration  float64   `json:"duration"`
	Timestamp time.Time `json:"timestamp"`
}

// PieceInfo represents a piece of a chunk for parallel download
type PieceInfo struct {
	ChunkID    int    `json:"chunk_id"`
	Quality    string `json:"quality"`
	PieceIndex int    `json:"piece_index"` // 0, 1, 2, 3
	Offset     int64  `json:"offset"`      // Start offset in chunk
	Size       int64  `json:"size"`        // Piece size
}

// Piece represents actual piece data
type Piece struct {
	Info PieceInfo `json:"info"`
	Data []byte    `json:"data"`
}

// Quality levels
const (
	Quality1080p = "1080p"
	Quality720p  = "720p"
	Quality480p  = "480p"
)

// ValidQualities returns all valid quality levels
func ValidQualities() []string {
	return []string{Quality1080p, Quality720p, Quality480p}
}

// IsValidQuality checks if quality is valid
func IsValidQuality(quality string) bool {
	for _, q := range ValidQualities() {
		if q == quality {
			return true
		}
	}
	return false
}

// SplitChunk splits a chunk into 4 pieces for parallel download
func SplitChunk(chunkID int, quality string, totalSize int64) []PieceInfo {
	pieceSize := totalSize / 4
	pieces := make([]PieceInfo, 4)
	
	for i := 0; i < 4; i++ {
		offset := int64(i) * pieceSize
		size := pieceSize
		
		// Last piece gets remainder
		if i == 3 {
			size = totalSize - offset
		}
		
		pieces[i] = PieceInfo{
			ChunkID:    chunkID,
			Quality:    quality,
			PieceIndex: i,
			Offset:     offset,
			Size:       size,
		}
	}
	
	return pieces
}

// AssemblePieces combines pieces into a complete chunk
func AssemblePieces(pieces []Piece) (*Chunk, error) {
	if len(pieces) == 0 {
		return nil, ErrNoPieces
	}
	
	// Sort pieces by index
	sortedPieces := make([]Piece, 4)
	for _, p := range pieces {
		if p.Info.PieceIndex < 0 || p.Info.PieceIndex >= 4 {
			return nil, ErrInvalidPieceIndex
		}
		sortedPieces[p.Info.PieceIndex] = p
	}
	
	// Calculate total size
	var totalSize int64
	for _, p := range sortedPieces {
		totalSize += int64(len(p.Data))
	}
	
	// Combine data
	data := make([]byte, totalSize)
	offset := 0
	for _, p := range sortedPieces {
		copy(data[offset:], p.Data)
		offset += len(p.Data)
	}
	
	return &Chunk{
		ID:      pieces[0].Info.ChunkID,
		Quality: pieces[0].Info.Quality,
		Data:    data,
		Size:    totalSize,
	}, nil
}
