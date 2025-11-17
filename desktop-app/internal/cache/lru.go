package cache

import (
	"container/list"
	"fmt"
	"sync"
)

// LRU implements Least Recently Used cache policy
type LRU struct {
	capacity int
	items    map[string]*list.Element
	list     *list.List
	mu       sync.Mutex
}

type lruItem struct {
	key      string
	chunkID  int
	quality  string
}

// NewLRU creates a new LRU cache
func NewLRU(capacity int) *LRU {
	return &LRU{
		capacity: capacity,
		items:    make(map[string]*list.Element),
		list:     list.New(),
	}
}

// Add adds an item to the LRU
func (lru *LRU) Add(chunkID int, quality string) {
	lru.mu.Lock()
	defer lru.mu.Unlock()
	
	key := lru.makeKey(chunkID, quality)
	if elem, exists := lru.items[key]; exists {
		lru.list.MoveToFront(elem)
		return
	}
	
	if lru.list.Len() >= lru.capacity {
		lru.evictOldest()
	}
	
	item := &lruItem{
		key:     key,
		chunkID: chunkID,
		quality: quality,
	}
	elem := lru.list.PushFront(item)
	lru.items[key] = elem
}

// Access marks an item as recently used
func (lru *LRU) Access(chunkID int, quality string) {
	lru.mu.Lock()
	defer lru.mu.Unlock()
	
	key := lru.makeKey(chunkID, quality)
	if elem, exists := lru.items[key]; exists {
		lru.list.MoveToFront(elem)
	}
}

// Remove removes an item from the LRU
func (lru *LRU) Remove(chunkID int, quality string) {
	lru.mu.Lock()
	defer lru.mu.Unlock()
	
	key := lru.makeKey(chunkID, quality)
	if elem, exists := lru.items[key]; exists {
		lru.list.Remove(elem)
		delete(lru.items, key)
	}
}

// Evict evicts the least recently used item
func (lru *LRU) Evict() (chunkID int, quality string, ok bool) {
	lru.mu.Lock()
	defer lru.mu.Unlock()
	
	return lru.evictOldest()
}

func (lru *LRU) evictOldest() (chunkID int, quality string, ok bool) {
	elem := lru.list.Back()
	if elem == nil {
		return 0, "", false
	}
	
	item := elem.Value.(*lruItem)
	lru.list.Remove(elem)
	delete(lru.items, item.key)
	
	return item.chunkID, item.quality, true
}

func (lru *LRU) makeKey(chunkID int, quality string) string {
	return fmt.Sprintf("%d-%s", chunkID, quality)
}

// Len returns the number of items
func (lru *LRU) Len() int {
	lru.mu.Lock()
	defer lru.mu.Unlock()
	return lru.list.Len()
}
