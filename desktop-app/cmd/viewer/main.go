package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"p2p-streaming/desktop-app/internal/api"
	"p2p-streaming/desktop-app/internal/cache"
	"p2p-streaming/desktop-app/internal/config"
	"p2p-streaming/desktop-app/internal/metrics"
	"p2p-streaming/desktop-app/internal/p2p"
	"p2p-streaming/desktop-app/internal/streaming"
	"p2p-streaming/desktop-app/pkg/utils"
)

func main() {
	// Parse command line flags
	configFile := flag.String("config", "configs/viewer.yaml", "Configuration file")
	roomID := flag.String("room", "default-room", "Room ID to join")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configFile)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Override room ID if provided
	if *roomID != "" {
		cfg.RoomID = *roomID
	}

	// Generate peer ID if not set
	if cfg.PeerID == "" {
		cfg.PeerID, _ = utils.GeneratePeerID()
	}

	utils.Info("🚀 Starting P2P Viewer")
	utils.Info("Peer ID: %s", utils.ShortID(cfg.PeerID))
	utils.Info("Room ID: %s", cfg.RoomID)

	// Initialize cache
	cacheManager, err := cache.NewManager(cfg.Cache.Dir, cfg.Cache.MaxSize)
	if err != nil {
		log.Fatalf("Failed to initialize cache: %v", err)
	}

	// Initialize metrics collector
	metricsCollector := metrics.NewCollector()

	// Initialize P2P manager
	p2pManager, err := p2p.NewManager(cfg.PeerID, cfg.RoomID, cfg.TrackerURL, cacheManager)
	if err != nil {
		log.Fatalf("Failed to initialize P2P manager: %v", err)
	}

	// Set up P2P event handlers
	p2pManager.OnPeerConnected(func(peerID string) {
		utils.Info("✅ Connected to peer %s", utils.ShortID(peerID))
		metricsCollector.SetPeerCount(p2pManager.GetPeerCount())
	})

	p2pManager.OnPeerDisconnected(func(peerID string) {
		utils.Info("❌ Disconnected from peer %s", utils.ShortID(peerID))
		metricsCollector.SetPeerCount(p2pManager.GetPeerCount())
	})

	// Start P2P manager
	if err := p2pManager.Start(); err != nil {
		log.Fatalf("Failed to start P2P manager: %v", err)
	}
	defer p2pManager.Stop()

	// Initialize chunk fetcher
	streamerURL := "http://localhost:3000" // Default streamer URL
	utils.Info("📡 Connecting to streamer: %s", streamerURL)
	chunkFetcher := streaming.NewChunkFetcher(p2pManager, cacheManager, streamerURL)

	// Initialize API server
	apiServer := api.NewServer(cfg.LocalAPIPort)

	// Set chunk handler - fetch chunks on demand
	apiServer.SetChunkFunc(func(chunkID int) ([]byte, error) {
		utils.Info("Viewer API: Chunk %d requested", chunkID)

		// Try to fetch chunk (P2P first, then HTTP fallback)
		chunk, err := chunkFetcher.FetchChunk(chunkID, "720p")
		if err != nil {
			utils.Error("Failed to fetch chunk %d: %v", chunkID, err)
			return nil, fmt.Errorf("chunk %d not available: %v", chunkID, err)
		}

		// Prefetch next chunks in background
		chunkFetcher.PrefetchNextChunks(chunkID, 3, "720p")

		return chunk.Data, nil
	})

	// Set playlist handler - fetch from streamer
	apiServer.SetPlaylistFunc(func() (string, error) {
		utils.Info("Viewer API: Playlist requested")

		// Fetch playlist from streamer and save locally
		playlistData, err := chunkFetcher.FetchPlaylist()
		if err != nil {
			return "", fmt.Errorf("failed to fetch playlist: %v", err)
		}

		// Save playlist to temporary file
		tmpFile := fmt.Sprintf("%s/playlist.m3u8", cfg.Cache.Dir)
		if err := os.WriteFile(tmpFile, playlistData, 0644); err != nil {
			return "", fmt.Errorf("failed to save playlist: %v", err)
		}

		return tmpFile, nil
	})

	apiServer.SetStatsFunc(func() map[string]interface{} {
		stats := metricsCollector.GetStats()
		stats["p2p"] = p2pManager.GetStats()
		stats["cache"] = cacheManager.GetStats()
		stats["fetcher"] = chunkFetcher.GetStats()
		return stats
	})

	// Start API server in goroutine
	go func() {
		if err := apiServer.Start(); err != nil {
			log.Printf("API server error: %v", err)
		}
	}()
	defer apiServer.Stop()

	// Start metrics broadcasting
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			stats := metricsCollector.GetStats()
			apiServer.BroadcastStats(stats)
		}
	}()

	utils.Info("✅ Viewer started successfully!")
	utils.Info("📺 Open http://localhost:%d in your browser", cfg.LocalAPIPort)

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	utils.Info("👋 Shutting down...")
}
