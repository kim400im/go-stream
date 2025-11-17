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
	"p2p-streaming/desktop-app/pkg/protocol"
	"p2p-streaming/desktop-app/pkg/utils"
)

func main() {
	configFile := flag.String("config", "configs/streamer.yaml", "Configuration file")
	roomID := flag.String("room", "default-room", "Room ID")
	flag.Parse()

	cfg, err := config.Load(*configFile)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if *roomID != "" {
		cfg.RoomID = *roomID
	}

	if cfg.PeerID == "" {
		cfg.PeerID, _ = utils.GeneratePeerID()
	}

	utils.Info("🎥 Starting P2P Streamer")
	utils.Info("Peer ID: %s", utils.ShortID(cfg.PeerID))
	utils.Info("Room ID: %s", cfg.RoomID)

	cacheManager, err := cache.NewManager(cfg.Cache.Dir, cfg.Cache.MaxSize)
	if err != nil {
		log.Fatalf("Failed to initialize cache: %v", err)
	}

	metricsCollector := metrics.NewCollector()

	p2pManager, err := p2p.NewManager(cfg.PeerID, cfg.RoomID, cfg.TrackerURL, cacheManager)
	if err != nil {
		log.Fatalf("Failed to initialize P2P manager: %v", err)
	}

	p2pManager.OnPeerConnected(func(peerID string) {
		utils.Info("✅ Peer connected: %s", utils.ShortID(peerID))
		metricsCollector.SetPeerCount(p2pManager.GetPeerCount())
	})

	utils.Info("Starting P2P manager...")
	if err := p2pManager.Start(); err != nil {
		log.Fatalf("❌ Failed to start P2P manager: %v", err)
	}
	utils.Info("✅ P2P manager started successfully!")
	defer p2pManager.Stop()

	// Initialize FFmpeg streaming
	inputPath := "data/source/test.mp4"
	outputDir := "data/segments"
	segmentTime := 5 // 5 seconds per segment

	utils.Info("🎬 Initializing FFmpeg streamer...")
	ffmpegStreamer, err := streaming.NewFFmpegStreamer(inputPath, outputDir, segmentTime)
	if err != nil {
		log.Fatalf("Failed to create FFmpeg streamer: %v", err)
	}

	// Initialize HLS manager
	hlsManager := streaming.NewHLSManager(outputDir)
	if err := hlsManager.Start(); err != nil {
		log.Fatalf("Failed to start HLS manager: %v", err)
	}

	// Initialize segmenter
	segmenter := streaming.NewSegmenter(hlsManager, cacheManager)

	// Set callback for when chunks are ready
	segmenter.OnChunkReady(func(chunkID int, path string) {
		utils.Info("📦 Chunk %d ready for P2P distribution", chunkID)
		// Announce new chunk to tracker
		chunkIDs := cacheManager.GetCachedChunks()
		p2pManager.AnnounceChunks(chunkIDs, cfg.Streaming.Qualities)
	})

	if err := segmenter.Start(); err != nil {
		log.Fatalf("Failed to start segmenter: %v", err)
	}
	defer segmenter.Stop()

	// Start FFmpeg streaming
	utils.Info("▶️  Starting FFmpeg process...")
	if err := ffmpegStreamer.Start(); err != nil {
		log.Fatalf("Failed to start FFmpeg: %v", err)
	}
	defer ffmpegStreamer.Stop()

	apiServer := api.NewServer(cfg.LocalAPIPort)

	// Set chunk handler for API
	apiServer.SetChunkFunc(func(chunkID int) ([]byte, error) {
		// Try to get chunk with default quality
		chunk, err := cacheManager.GetChunk(chunkID, "720p")
		if err != nil {
			return nil, fmt.Errorf("chunk %d not found: %v", chunkID, err)
		}
		return chunk.Data, nil
	})

	// Set playlist handler for API
	apiServer.SetPlaylistFunc(func() (string, error) {
		playlistPath := ffmpegStreamer.GetPlaylistPath()
		if _, err := os.Stat(playlistPath); os.IsNotExist(err) {
			return "", fmt.Errorf("playlist not found")
		}
		return playlistPath, nil
	})

	apiServer.SetStatsFunc(func() map[string]interface{} {
		stats := metricsCollector.GetStats()
		stats["p2p"] = p2pManager.GetStats()
		stats["cache"] = cacheManager.GetStats()
		stats["role"] = protocol.RoleStreamer
		stats["streaming"] = map[string]interface{}{
			"ffmpeg_running": ffmpegStreamer.IsRunning(),
			"segment_count":  hlsManager.GetSegmentCount(),
			"chunks_cached":  len(cacheManager.GetCachedChunks()),
		}
		return stats
	})

	go func() {
		if err := apiServer.Start(); err != nil {
			log.Printf("API server error: %v", err)
		}
	}()
	defer apiServer.Stop()

	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			apiServer.BroadcastStats(metricsCollector.GetStats())
		}
	}()

	// Announce to tracker periodically
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			chunkIDs := cacheManager.GetCachedChunks()
			if len(chunkIDs) > 0 {
				p2pManager.AnnounceChunks(chunkIDs, cfg.Streaming.Qualities)
			}
		}
	}()

	utils.Info("✅ Streamer started!")
	utils.Info("🌐 Open http://localhost:%d", cfg.LocalAPIPort)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	utils.Info("👋 Shutting down...")
}
