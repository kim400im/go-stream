package signaling

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrRoomNotFound = errors.New("room not found")
	ErrRoomFull     = errors.New("room is full")
	ErrPeerExists   = errors.New("peer already exists")
)

// Peer represents a connected peer
type Peer struct {
	ID        string
	RoomID    string
	Role      string // "streamer" or "viewer"
	Conn      *Client
	JoinedAt  time.Time
	LastSeen  time.Time
	ChunkIDs  []int
	Qualities []string
}

// Room represents a streaming room
type Room struct {
	ID        string
	CreatedAt time.Time
	Streamer  *Peer
	Viewers   map[string]*Peer
	mu        sync.RWMutex
	maxPeers  int
}

// RoomManager manages all rooms
type RoomManager struct {
	rooms           map[string]*Room
	mu              sync.RWMutex
	maxPeersPerRoom int
}

// NewRoomManager creates a new room manager
func NewRoomManager(maxPeersPerRoom int) *RoomManager {
	return &RoomManager{
		rooms:           make(map[string]*Room),
		maxPeersPerRoom: maxPeersPerRoom,
	}
}

// CreateRoom creates a new room
func (rm *RoomManager) CreateRoom(roomID string) *Room {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if room, exists := rm.rooms[roomID]; exists {
		return room
	}

	room := &Room{
		ID:        roomID,
		CreatedAt: time.Now(),
		Viewers:   make(map[string]*Peer),
		maxPeers:  rm.maxPeersPerRoom,
	}

	rm.rooms[roomID] = room
	return room
}

// GetRoom retrieves a room
func (rm *RoomManager) GetRoom(roomID string) (*Room, error) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	room, exists := rm.rooms[roomID]
	if !exists {
		return nil, ErrRoomNotFound
	}

	return room, nil
}

// DeleteRoom deletes a room
func (rm *RoomManager) DeleteRoom(roomID string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	delete(rm.rooms, roomID)
}

// GetRooms returns all rooms
func (rm *RoomManager) GetRooms() []*Room {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	rooms := make([]*Room, 0, len(rm.rooms))
	for _, room := range rm.rooms {
		rooms = append(rooms, room)
	}

	return rooms
}

// AddPeer adds a peer to the room
func (r *Room) AddPeer(peer *Peer) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if peer.Role == "streamer" {
		if r.Streamer != nil {
			return errors.New("room already has a streamer")
		}
		r.Streamer = peer
	} else {
		if len(r.Viewers) >= r.maxPeers {
			return ErrRoomFull
		}
		if _, exists := r.Viewers[peer.ID]; exists {
			return ErrPeerExists
		}
		r.Viewers[peer.ID] = peer
	}

	return nil
}

// RemovePeer removes a peer from the room
func (r *Room) RemovePeer(peerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.Streamer != nil && r.Streamer.ID == peerID {
		r.Streamer = nil
	}

	delete(r.Viewers, peerID)
}

// GetPeer retrieves a peer
func (r *Room) GetPeer(peerID string) *Peer {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.Streamer != nil && r.Streamer.ID == peerID {
		return r.Streamer
	}

	return r.Viewers[peerID]
}

// GetAllPeers returns all peers in the room
func (r *Room) GetAllPeers() []*Peer {
	r.mu.RLock()
	defer r.mu.RUnlock()

	peers := make([]*Peer, 0, len(r.Viewers)+1)

	if r.Streamer != nil {
		peers = append(peers, r.Streamer)
	}

	for _, viewer := range r.Viewers {
		peers = append(peers, viewer)
	}

	return peers
}

// PeerCount returns the number of peers
func (r *Room) PeerCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	count := len(r.Viewers)
	if r.Streamer != nil {
		count++
	}

	return count
}

// Broadcast sends a message to all peers in the room
func (r *Room) Broadcast(msg *Message, excludePeerID string) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.Streamer != nil && r.Streamer.ID != excludePeerID {
		r.Streamer.Conn.Send <- msg
	}

	for _, viewer := range r.Viewers {
		if viewer.ID != excludePeerID {
			viewer.Conn.Send <- msg
		}
	}
}

// IsEmpty checks if room is empty
func (r *Room) IsEmpty() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.Streamer == nil && len(r.Viewers) == 0
}
