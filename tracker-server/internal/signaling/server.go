package signaling

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

// Client represents a WebSocket client connection
type Client struct {
	ID       string
	Conn     *websocket.Conn
	Send     chan *Message
	Server   *Server
	mu       sync.Mutex
}

// Server manages WebSocket connections and signaling
type Server struct {
	clients      map[string]*Client
	roomManager  *RoomManager
	register     chan *Client
	unregister   chan *Client
	mu           sync.RWMutex
}

// NewServer creates a new signaling server
func NewServer(maxPeersPerRoom int) *Server {
	return &Server{
		clients:     make(map[string]*Client),
		roomManager: NewRoomManager(maxPeersPerRoom),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
	}
}

// Run starts the server's main loop
func (s *Server) Run() {
	for {
		select {
		case client := <-s.register:
			s.mu.Lock()
			s.clients[client.ID] = client
			s.mu.Unlock()
			log.Printf("Client registered: %s", client.ID)
			
		case client := <-s.unregister:
			if _, ok := s.clients[client.ID]; ok {
				s.mu.Lock()
				delete(s.clients, client.ID)
				s.mu.Unlock()
				close(client.Send)
				log.Printf("Client unregistered: %s", client.ID)
			}
		}
	}
}

// HandleWebSocket handles WebSocket connections
func (s *Server) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	
	// Generate client ID (will be replaced by peer ID from join message)
	clientID := generateID()
	
	client := &Client{
		ID:     clientID,
		Conn:   conn,
		Send:   make(chan *Message, 256),
		Server: s,
	}
	
	s.register <- client
	
	// Start read and write goroutines
	go client.writePump()
	go client.readPump()
}

// readPump reads messages from WebSocket connection
func (c *Client) readPump() {
	defer func() {
		c.Server.unregister <- c
		c.Conn.Close()
	}()
	
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	
	for {
		_, data, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
		
		var msg Message
		if err := json.Unmarshal(data, &msg); err != nil {
			log.Printf("JSON unmarshal error: %v", err)
			continue
		}
		
		c.handleMessage(&msg)
	}
}

// writePump writes messages to WebSocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()
	
	for {
		select {
		case msg, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			
			data, err := json.Marshal(msg)
			if err != nil {
				log.Printf("JSON marshal error: %v", err)
				continue
			}
			
			if err := c.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
			
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage processes incoming messages
func (c *Client) handleMessage(msg *Message) {
	switch msg.Type {
	case TypeJoin:
		c.handleJoin(msg)
	case TypeLeave:
		c.handleLeave(msg)
	case TypeOffer, TypeAnswer, TypeICE:
		c.handleSignaling(msg)
	case TypeAnnounce:
		c.handleAnnounce(msg)
	case TypeQuery:
		c.handleQuery(msg)
	case TypeHeartbeat:
		c.handleHeartbeat(msg)
	default:
		log.Printf("Unknown message type: %s", msg.Type)
	}
}

// handleJoin handles join room messages
func (c *Client) handleJoin(msg *Message) {
	var joinMsg JoinMessage
	if err := msg.GetData(&joinMsg); err != nil {
		log.Printf("Invalid join message: %v", err)
		return
	}
	
	// Update client ID with peer ID
	c.ID = joinMsg.PeerID
	
	room := c.Server.roomManager.CreateRoom(joinMsg.RoomID)
	
	peer := &Peer{
		ID:       joinMsg.PeerID,
		RoomID:   joinMsg.RoomID,
		Role:     joinMsg.Role,
		Conn:     c,
		JoinedAt: time.Now(),
		LastSeen: time.Now(),
	}
	
	if err := room.AddPeer(peer); err != nil {
		errMsg := NewMessage(TypeError)
		errMsg.SetData(ErrorMessage{Code: "JOIN_FAILED", Message: err.Error()})
		c.Send <- errMsg
		return
	}
	
	log.Printf("Peer %s joined room %s as %s", joinMsg.PeerID, joinMsg.RoomID, joinMsg.Role)
}

// handleLeave handles leave room messages
func (c *Client) handleLeave(msg *Message) {
	var leaveMsg LeaveMessage
	if err := msg.GetData(&leaveMsg); err != nil {
		return
	}
	
	room, err := c.Server.roomManager.GetRoom(leaveMsg.RoomID)
	if err != nil {
		return
	}
	
	room.RemovePeer(leaveMsg.PeerID)
	
	if room.IsEmpty() {
		c.Server.roomManager.DeleteRoom(leaveMsg.RoomID)
	}
}

// handleSignaling handles WebRTC signaling messages
func (c *Client) handleSignaling(msg *Message) {
	// Forward signaling message to target peer
	c.Server.mu.RLock()
	targetClient, exists := c.Server.clients[msg.Target]
	c.Server.mu.RUnlock()
	
	if !exists {
		errMsg := NewMessage(TypeError)
		errMsg.SetData(ErrorMessage{Code: "PEER_NOT_FOUND", Message: "Target peer not found"})
		c.Send <- errMsg
		return
	}
	
	targetClient.Send <- msg
}

// handleAnnounce handles chunk announce messages
func (c *Client) handleAnnounce(msg *Message) {
	var announceMsg AnnounceMessage
	if err := msg.GetData(&announceMsg); err != nil {
		return
	}
	
	room, err := c.Server.roomManager.GetRoom(announceMsg.RoomID)
	if err != nil {
		return
	}
	
	peer := room.GetPeer(announceMsg.PeerID)
	if peer != nil {
		peer.ChunkIDs = announceMsg.ChunkIDs
		peer.Qualities = announceMsg.Qualities
		peer.LastSeen = time.Now()
	}
}

// handleQuery handles peer query messages
func (c *Client) handleQuery(msg *Message) {
	var queryMsg QueryMessage
	if err := msg.GetData(&queryMsg); err != nil {
		return
	}
	
	room, err := c.Server.roomManager.GetRoom(queryMsg.RoomID)
	if err != nil {
		return
	}
	
	// Find peers with the requested chunk
	var peerIDs []string
	for _, peer := range room.GetAllPeers() {
		if hasChunk(peer, queryMsg.ChunkID, queryMsg.Quality) {
			peerIDs = append(peerIDs, peer.ID)
		}
	}
	
	responseMsg := NewMessage(TypePeerList)
	responseMsg.SetData(PeerListMessage{
		ChunkID: queryMsg.ChunkID,
		Quality: queryMsg.Quality,
		Peers:   peerIDs,
	})
	
	c.Send <- responseMsg
}

// handleHeartbeat handles heartbeat messages
func (c *Client) handleHeartbeat(msg *Message) {
	var hbMsg HeartbeatMessage
	if err := msg.GetData(&hbMsg); err != nil {
		return
	}
	
	// Update last seen time for all rooms this peer is in
	for _, room := range c.Server.roomManager.GetRooms() {
		peer := room.GetPeer(hbMsg.PeerID)
		if peer != nil {
			peer.LastSeen = time.Now()
		}
	}
}

// hasChunk checks if peer has a specific chunk
func hasChunk(peer *Peer, chunkID int, quality string) bool {
	hasQuality := false
	for _, q := range peer.Qualities {
		if q == quality {
			hasQuality = true
			break
		}
	}
	if !hasQuality {
		return false
	}
	
	for _, id := range peer.ChunkIDs {
		if id == chunkID {
			return true
		}
	}
	
	return false
}

// generateID generates a random ID
func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
