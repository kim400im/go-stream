package cache

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"p2p-streaming/desktop-app/pkg/protocol"
)

// Storage handles disk I/O for chunks
type Storage struct {
	baseDir string
}

// ChunkFileInfo contains file metadata
type ChunkFileInfo struct {
	ChunkID  int
	Quality  string
	Size     int64
	ModTime  time.Time
}

// NewStorage creates a new storage manager
func NewStorage(baseDir string) (*Storage, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, err
	}
	return &Storage{baseDir: baseDir}, nil
}

// WriteChunk writes a chunk to disk
func (s *Storage) WriteChunk(chunk *protocol.Chunk) error {
	filepath := s.getChunkPath(chunk.ID, chunk.Quality)
	dir := filepath[:len(filepath)-len(filepath[len(filepath)-20:])]
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(filepath, chunk.Data, 0644)
}

// ReadChunk reads a chunk from disk
func (s *Storage) ReadChunk(chunkID int, quality string) (*protocol.Chunk, error) {
	data, err := os.ReadFile(s.getChunkPath(chunkID, quality))
	if err != nil {
		return nil, err
	}
	return &protocol.Chunk{
		ID:      chunkID,
		Quality: quality,
		Data:    data,
		Size:    int64(len(data)),
	}, nil
}

// DeleteChunk deletes a chunk from disk
func (s *Storage) DeleteChunk(chunkID int, quality string) error {
	return os.Remove(s.getChunkPath(chunkID, quality))
}

// ListChunks lists all cached chunks
func (s *Storage) ListChunks() ([]ChunkFileInfo, error) {
	var chunks []ChunkFileInfo
	err := filepath.Walk(s.baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if filepath.Ext(path) == ".chunk" {
			var chunkID int
			var quality string
			fmt.Sscanf(filepath.Base(path), "chunk_%d_%s.chunk", &chunkID, &quality)
			chunks = append(chunks, ChunkFileInfo{
				ChunkID: chunkID,
				Quality: quality,
				Size:    info.Size(),
				ModTime: info.ModTime(),
			})
		}
		return nil
	})
	return chunks, err
}

// Clear removes all chunks
func (s *Storage) Clear() error {
	return os.RemoveAll(s.baseDir)
}

func (s *Storage) getChunkPath(chunkID int, quality string) string {
	return filepath.Join(s.baseDir, fmt.Sprintf("chunk_%d_%s.chunk", chunkID, quality))
}
