package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"p2p-streaming/desktop-app/pkg/utils"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Server struct {
	port            int
	router          *mux.Router
	httpServer      *http.Server
	wsClients       map[*websocket.Conn]bool
	mu              sync.RWMutex
	getStatsFunc    func() map[string]interface{}
	getChunkFunc    func(chunkID int) ([]byte, error)
	getPlaylistFunc func() (string, error)
}

func NewServer(port int) *Server {
	s := &Server{
		port:      port,
		router:    mux.NewRouter(),
		wsClients: make(map[*websocket.Conn]bool),
	}
	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.router.HandleFunc("/api/stats", s.handleStats).Methods("GET")
	s.router.HandleFunc("/api/chunk/{id:[0-9]+}", s.handleChunk).Methods("GET")
	s.router.HandleFunc("/api/playlist.m3u8", s.handlePlaylist).Methods("GET")
	s.router.HandleFunc("/ws", s.handleWebSocket)
	s.router.PathPrefix("/").Handler(http.FileServer(http.Dir("./web")))
	s.router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			next.ServeHTTP(w, r)
		})
	})
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.port)
	s.httpServer = &http.Server{Addr: addr, Handler: s.router}
	utils.Info("API server on http://localhost%s", addr)
	return s.httpServer.ListenAndServe()
}

func (s *Server) Stop() error {
	if s.httpServer != nil {
		return s.httpServer.Close()
	}
	return nil
}

func (s *Server) SetStatsFunc(f func() map[string]interface{}) {
	s.getStatsFunc = f
}

func (s *Server) SetChunkFunc(f func(chunkID int) ([]byte, error)) {
	s.getChunkFunc = f
}

func (s *Server) SetPlaylistFunc(f func() (string, error)) {
	s.getPlaylistFunc = f
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	var stats map[string]interface{}
	if s.getStatsFunc != nil {
		stats = s.getStatsFunc()
	} else {
		stats = map[string]interface{}{"status": "ok"}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	s.mu.Lock()
	s.wsClients[conn] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.wsClients, conn)
		s.mu.Unlock()
		conn.Close()
	}()
	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}
	}
}

func (s *Server) BroadcastStats(stats map[string]interface{}) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for conn := range s.wsClients {
		conn.WriteJSON(stats)
	}
}

func (s *Server) handleChunk(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chunkIDStr := vars["id"]

	chunkID, err := strconv.Atoi(chunkIDStr)
	if err != nil {
		http.Error(w, "Invalid chunk ID", http.StatusBadRequest)
		return
	}

	if s.getChunkFunc == nil {
		http.Error(w, "Chunk handler not configured", http.StatusInternalServerError)
		return
	}

	data, err := s.getChunkFunc(chunkID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Chunk not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "video/MP2T")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "public, max-age=31536000")
	w.Write(data)
}

func (s *Server) handlePlaylist(w http.ResponseWriter, r *http.Request) {
	if s.getPlaylistFunc == nil {
		http.Error(w, "Playlist handler not configured", http.StatusInternalServerError)
		return
	}

	playlistPath, err := s.getPlaylistFunc()
	if err != nil {
		http.Error(w, fmt.Sprintf("Playlist not found: %v", err), http.StatusNotFound)
		return
	}

	// Read and serve playlist file
	file, err := os.Open(playlistPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to open playlist: %v", err), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-cache")
	io.Copy(w, file)
}
