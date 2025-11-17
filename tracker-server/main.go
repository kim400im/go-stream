package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
	
	"github.com/gorilla/mux"
	
	"p2p-streaming/tracker-server/api"
	"p2p-streaming/tracker-server/internal/config"
	"p2p-streaming/tracker-server/internal/signaling"
	"p2p-streaming/tracker-server/internal/tracker"
	"p2p-streaming/tracker-server/internal/metrics"
)

func main() {
	// Load configuration
	cfg, err := config.Load("configs/tracker.yaml")
	if err != nil {
		log.Printf("Failed to load config, using defaults: %v", err)
		cfg = config.Default()
	}
	
	log.Printf("Starting tracker server on %s:%d", cfg.Server.Host, cfg.Server.Port)
	
	// Create signaling server
	sigServer := signaling.NewServer(cfg.Tracker.MaxPeersPerRoom)
	go sigServer.Run()
	
	// Create tracker
	peerTimeout := time.Duration(cfg.Tracker.PeerTimeout) * time.Second
	trackerInstance := tracker.NewTracker(peerTimeout)
	
	// Create metrics collector
	metricsCollector := metrics.NewCollector(1000, cfg.Metrics.OutputPath)
	
	// Start metrics collection if enabled
	if cfg.Metrics.Enabled {
		go collectMetrics(trackerInstance, metricsCollector, cfg.Metrics.CollectInterval)
	}
	
	// Create API handler
	handler := api.NewHandler(sigServer, trackerInstance, metricsCollector)
	
	// Setup routes
	router := mux.NewRouter()
	
	// WebSocket endpoint
	router.HandleFunc("/ws", sigServer.HandleWebSocket)
	
	// API endpoints
	router.HandleFunc("/api/stats", handler.HandleStats).Methods("GET")
	router.HandleFunc("/api/metrics", handler.HandleMetrics).Methods("GET")
	router.HandleFunc("/health", handler.HandleHealth).Methods("GET")
	
	// CORS middleware
	router.Use(corsMiddleware)
	
	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}
	
	log.Printf("Tracker server listening on %s", addr)
	log.Printf("WebSocket endpoint: ws://%s/ws", addr)
	log.Fatal(server.ListenAndServe())
}

// collectMetrics periodically collects metrics
func collectMetrics(t *tracker.Tracker, collector *metrics.Collector, intervalSec int) {
	ticker := time.NewTicker(time.Duration(intervalSec) * time.Second)
	defer ticker.Stop()
	
	for range ticker.C {
		stats := metrics.Stats{
			TotalPeers:   t.GetPeerManager().GetPeerCount(),
			TotalChunks:  t.GetChunkIndex().GetChunkCount(),
			PeersByRoom:  make(map[string]int),
			ChunksByRoom: make(map[string]int),
		}
		
		collector.Record(stats)
	}
}

// corsMiddleware adds CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}
