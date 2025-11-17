package cache

import (
	"fmt"
	"sync"
	"time"
)

// Index maintains an index of cached chunks
type Index struct {
	chunks map[string]*ChunkEntry
	mu     sync.RWMutex
}

// ChunkEntry represents a cached chunk entry
type ChunkEntry struct {
	ChunkID   int
	Quality   string
	Size      int64
	CachedAt  time.Time
}

// NewIndex creates a new chunk index
func NewIndex() *Index {
	return &Index{
		chunks: make(map[string]*ChunkEntry),
	}
}

// Add adds a chunk to the index
func (idx *Index) Add(chunkID int, quality string, size int64, cachedAt time.Time) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	
	key := idx.makeKey(chunkID, quality)
	idx.chunks[key] = &ChunkEntry{
		ChunkID:  chunkID,
		Quality:  quality,
		Size:     size,
		CachedAt: cachedAt,
	}
}

// Remove removes a chunk from the index
func (idx *Index) Remove(chunkID int, quality string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	
	key := idx.makeKey(chunkID, quality)
	delete(idx.chunks, key)
}

// Has checks if a chunk exists in the index
func (idx *Index) Has(chunkID int, quality string) bool {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	
	key := idx.makeKey(chunkID, quality)
	_, exists := idx.chunks[key]
	return exists
}

// GetSize returns the size of a chunk
func (idx *Index) GetSize(chunkID int, quality string) int64 {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	
	key := idx.makeKey(chunkID, quality)
	if entry, exists := idx.chunks[key]; exists {
		return entry.Size
	}
	return 0
}

// GetAllChunkIDs returns all unique chunk IDs
func (idx *Index) GetAllChunkIDs() []int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	
	idMap := make(map[int]bool)
	for _, entry := range idx.chunks {
		idMap[entry.ChunkID] = true
	}
	
	ids := make([]int, 0, len(idMap))
	for id := range idMap {
		ids = append(ids, id)
	}
	return ids
}

// GetQualities returns all qualities for a chunk
func (idx *Index) GetQualities(chunkID int) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	
	qualities := make([]string, 0)
	for _, entry := range idx.chunks {
		if entry.ChunkID == chunkID {
			qualities = append(qualities, entry.Quality)
		}
	}
	return qualities
}

func (idx *Index) makeKey(chunkID int, quality string) string {
	return fmt.Sprintf("%d-%s", chunkID, quality)
}

// Count returns the number of cached chunks
func (idx *Index) Count() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.chunks)
}
