package cache

import (
	"errors"
	"sync"
	"time"

	"p2p-streaming/desktop-app/pkg/protocol"
	"p2p-streaming/desktop-app/pkg/utils"
)

var (
	ErrChunkNotFound = errors.New("chunk not found in cache")
	ErrCacheFull     = errors.New("cache is full")
)

// Manager manages chunk caching
type Manager struct {
	storage     *Storage
	index       *Index
	lru         *LRU
	maxSize     int64
	currentSize int64
	mu          sync.RWMutex
}

// NewManager creates a new cache manager
func NewManager(cacheDir string, maxSize int64) (*Manager, error) {
	storage, err := NewStorage(cacheDir)
	if err != nil {
		return nil, err
	}
	
	manager := &Manager{
		storage: storage,
		index:   NewIndex(),
		lru:     NewLRU(1000),
		maxSize: maxSize,
	}
	
	if err := manager.loadCache(); err != nil {
		utils.Warn("Failed to load cache: %v", err)
	}
	
	utils.Info("Cache manager initialized (max: %s)", utils.FormatBytes(maxSize))
	return manager, nil
}

// StoreChunk stores a chunk in the cache
func (m *Manager) StoreChunk(chunk *protocol.Chunk) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if m.index.Has(chunk.ID, chunk.Quality) {
		m.lru.Access(chunk.ID, chunk.Quality)
		return nil
	}
	
	if m.currentSize+chunk.Size > m.maxSize {
		if err := m.evictChunks(chunk.Size); err != nil {
			return err
		}
	}
	
	if err := m.storage.WriteChunk(chunk); err != nil {
		return err
	}
	
	m.index.Add(chunk.ID, chunk.Quality, chunk.Size, time.Now())
	m.lru.Add(chunk.ID, chunk.Quality)
	m.currentSize += chunk.Size
	
	utils.Debug("Cached chunk %d %s (%s)", chunk.ID, chunk.Quality, utils.FormatBytes(chunk.Size))
	return nil
}

// GetChunk retrieves a chunk from the cache
func (m *Manager) GetChunk(chunkID int, quality string) (*protocol.Chunk, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if !m.index.Has(chunkID, quality) {
		return nil, ErrChunkNotFound
	}
	
	chunk, err := m.storage.ReadChunk(chunkID, quality)
	if err != nil {
		m.removeChunkFromCache(chunkID, quality)
		return nil, err
	}
	
	m.lru.Access(chunkID, quality)
	return chunk, nil
}

// GetPiece retrieves a piece from a chunk
func (m *Manager) GetPiece(chunkID int, quality string, pieceIndex int) (*protocol.Piece, error) {
	chunk, err := m.GetChunk(chunkID, quality)
	if err != nil {
		return nil, err
	}
	
	pieces := protocol.SplitChunk(chunkID, quality, chunk.Size)
	if pieceIndex < 0 || pieceIndex >= len(pieces) {
		return nil, errors.New("invalid piece index")
	}
	
	pieceInfo := pieces[pieceIndex]
	start := pieceInfo.Offset
	end := start + pieceInfo.Size
	if end > int64(len(chunk.Data)) {
		end = int64(len(chunk.Data))
	}
	
	return &protocol.Piece{
		Info: pieceInfo,
		Data: chunk.Data[start:end],
	}, nil
}

// HasChunk checks if a chunk exists in the cache
func (m *Manager) HasChunk(chunkID int, quality string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.index.Has(chunkID, quality)
}

// GetCachedChunks returns all cached chunk IDs
func (m *Manager) GetCachedChunks() []int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.index.GetAllChunkIDs()
}

// GetCachedQualities returns all cached qualities for a chunk
func (m *Manager) GetCachedQualities(chunkID int) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.index.GetQualities(chunkID)
}

func (m *Manager) evictChunks(requiredSpace int64) error {
	freed := int64(0)
	for freed < requiredSpace {
		chunkID, quality, ok := m.lru.Evict()
		if !ok {
			return ErrCacheFull
		}
		size := m.index.GetSize(chunkID, quality)
		m.storage.DeleteChunk(chunkID, quality)
		m.index.Remove(chunkID, quality)
		freed += size
		m.currentSize -= size
		utils.Debug("Evicted chunk %d %s", chunkID, quality)
	}
	return nil
}

func (m *Manager) removeChunkFromCache(chunkID int, quality string) {
	size := m.index.GetSize(chunkID, quality)
	m.storage.DeleteChunk(chunkID, quality)
	m.index.Remove(chunkID, quality)
	m.lru.Remove(chunkID, quality)
	m.currentSize -= size
}

func (m *Manager) loadCache() error {
	chunks, err := m.storage.ListChunks()
	if err != nil {
		return err
	}
	for _, info := range chunks {
		m.index.Add(info.ChunkID, info.Quality, info.Size, info.ModTime)
		m.lru.Add(info.ChunkID, info.Quality)
		m.currentSize += info.Size
	}
	utils.Info("Loaded %d chunks (%s)", len(chunks), utils.FormatBytes(m.currentSize))
	return nil
}

// Clear clears all cached chunks
func (m *Manager) Clear() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.storage.Clear(); err != nil {
		return err
	}
	m.index = NewIndex()
	m.lru = NewLRU(1000)
	m.currentSize = 0
	return nil
}

// GetStats returns cache statistics
func (m *Manager) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return map[string]interface{}{
		"max_size":     m.maxSize,
		"current_size": m.currentSize,
		"used_percent": float64(m.currentSize) / float64(m.maxSize) * 100,
		"chunk_count":  len(m.index.GetAllChunkIDs()),
	}
}
