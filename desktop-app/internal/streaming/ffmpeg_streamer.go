package streaming

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"p2p-streaming/desktop-app/pkg/utils"
)

// Common errors
var (
	ErrNotImplemented = errors.New("not implemented")
)

// FFmpegStreamer manages FFmpeg process for HLS streaming
type FFmpegStreamer struct {
	inputPath     string
	outputDir     string
	segmentPrefix string
	segmentTime   int
	cmd           *exec.Cmd
	running       bool
	mu            sync.Mutex
}

// NewFFmpegStreamer creates a new FFmpeg streamer
func NewFFmpegStreamer(inputPath, outputDir string, segmentTime int) (*FFmpegStreamer, error) {
	// Check if input file exists
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("input file not found: %s", inputPath)
	}

	// Create output directory if not exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %v", err)
	}

	return &FFmpegStreamer{
		inputPath:     inputPath,
		outputDir:     outputDir,
		segmentPrefix: "segment",
		segmentTime:   segmentTime,
		running:       false,
	}, nil
}

// Start starts FFmpeg streaming process
func (f *FFmpegStreamer) Start() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.running {
		return fmt.Errorf("streamer already running")
	}

	playlistPath := filepath.Join(f.outputDir, "playlist.m3u8")
	segmentPattern := filepath.Join(f.outputDir, f.segmentPrefix+"_%03d.ts")

	// FFmpeg command for HLS streaming
	// -re: read input at native frame rate (real-time)
	// -stream_loop -1: loop the input indefinitely
	// -c:v libx264: H.264 video codec
	// -b:v 2M: video bitrate 2 Mbps
	// -c:a aac: AAC audio codec
	// -hls_time: segment duration in seconds
	// -hls_list_size 10: keep last 10 segments in playlist
	// -hls_flags delete_segments: delete old segments
	args := []string{
		"-re",
		"-stream_loop", "-1",
		"-i", f.inputPath,
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-b:v", "2M",
		"-maxrate", "2M",
		"-bufsize", "4M",
		"-c:a", "aac",
		"-b:a", "128k",
		"-f", "hls",
		"-hls_time", fmt.Sprintf("%d", f.segmentTime),
		"-hls_list_size", "10",
		"-hls_flags", "delete_segments+append_list",
		"-hls_segment_type", "mpegts",
		"-hls_segment_filename", segmentPattern,
		playlistPath,
	}

	utils.Info("Starting FFmpeg streamer...")
	utils.Info("Input: %s", f.inputPath)
	utils.Info("Output: %s", f.outputDir)
	utils.Info("Segment duration: %d seconds", f.segmentTime)

	f.cmd = exec.Command("ffmpeg", args...)
	f.cmd.Stdout = os.Stdout
	f.cmd.Stderr = os.Stderr

	if err := f.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start FFmpeg: %v", err)
	}

	f.running = true
	utils.Info("✅ FFmpeg streamer started (PID: %d)", f.cmd.Process.Pid)

	// Monitor process in background
	go f.monitor()

	return nil
}

// Stop stops the FFmpeg process
func (f *FFmpegStreamer) Stop() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.running || f.cmd == nil {
		return nil
	}

	utils.Info("Stopping FFmpeg streamer...")

	// Send interrupt signal
	if err := f.cmd.Process.Signal(os.Interrupt); err != nil {
		utils.Warn("Failed to send interrupt signal: %v", err)
		// Force kill if interrupt fails
		f.cmd.Process.Kill()
	}

	// Wait for process to exit
	f.cmd.Wait()
	f.running = false

	utils.Info("FFmpeg streamer stopped")
	return nil
}

// IsRunning returns whether the streamer is running
func (f *FFmpegStreamer) IsRunning() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.running
}

// GetOutputDir returns the output directory path
func (f *FFmpegStreamer) GetOutputDir() string {
	return f.outputDir
}

// GetPlaylistPath returns the playlist file path
func (f *FFmpegStreamer) GetPlaylistPath() string {
	return filepath.Join(f.outputDir, "playlist.m3u8")
}

// monitor monitors the FFmpeg process
func (f *FFmpegStreamer) monitor() {
	if f.cmd == nil {
		return
	}

	err := f.cmd.Wait()

	f.mu.Lock()
	f.running = false
	f.mu.Unlock()

	if err != nil {
		utils.Error("FFmpeg process exited with error: %v", err)
	} else {
		utils.Info("FFmpeg process exited normally")
	}
}

// GetSegmentPath returns the path for a segment number
func (f *FFmpegStreamer) GetSegmentPath(segmentNum int) string {
	filename := fmt.Sprintf("%s_%03d.ts", f.segmentPrefix, segmentNum)
	return filepath.Join(f.outputDir, filename)
}

// WaitForSegment waits for a segment file to be created
func (f *FFmpegStreamer) WaitForSegment(segmentNum int, timeout time.Duration) error {
	segmentPath := f.GetSegmentPath(segmentNum)
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		if _, err := os.Stat(segmentPath); err == nil {
			// File exists and is readable
			time.Sleep(100 * time.Millisecond) // Wait a bit for file to be fully written
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}

	return fmt.Errorf("timeout waiting for segment %d", segmentNum)
}
