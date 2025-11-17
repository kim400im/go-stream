# P2P Video Streaming Guide

This document explains how to use the P2P video streaming feature.

## 🎬 Overview

The P2P streaming system now supports actual video streaming using FFmpeg and HLS (HTTP Live Streaming). Videos are automatically segmented into chunks and distributed via P2P network.

## 📋 Architecture

```
┌─────────────────┐
│  test.mp4       │
│  (Source Video) │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  FFmpeg         │
│  (Encoder)      │
└────────┬────────┘
         │
         ▼
┌─────────────────┐      ┌──────────────┐
│  HLS Segments   │─────▶│  Segmenter   │
│  segment_*.ts   │      └──────┬───────┘
│  playlist.m3u8  │             │
└─────────────────┘             ▼
                        ┌──────────────┐
                        │  Cache       │
                        └──────┬───────┘
                               │
                   ┌───────────┴───────────┐
                   ▼                       ▼
           ┌───────────────┐      ┌──────────────┐
           │  P2P Upload   │      │  HTTP API    │
           │  (To Peers)   │      │  (Local)     │
           └───────────────┘      └──────┬───────┘
                                          │
                                          ▼
                                  ┌──────────────┐
                                  │  HLS Player  │
                                  │  (Browser)   │
                                  └──────────────┘
```

## 🚀 Quick Start

### Prerequisites

1. **FFmpeg** (version 6.0+)
   ```bash
   # Ubuntu/Debian
   sudo apt install ffmpeg
   
   # macOS
   brew install ffmpeg
   ```

2. **Go** (version 1.20+)

3. **Test Video** at `data/source/test.mp4`

### Running the System

#### Option 1: Use the Test Script (Recommended)

```bash
./test-streaming.sh
```

This will:
- Check all prerequisites
- Build all components
- Show you the commands to run

#### Option 2: Manual Setup

**Terminal 1 - Start Tracker:**
```bash
cd tracker-server
go run main.go
```

**Terminal 2 - Start Streamer:**
```bash
cd desktop-app
go run cmd/streamer/main.go
```

**Terminal 3 - Start Viewer:**
```bash
cd desktop-app
go run cmd/viewer/main.go
```

### Accessing the UI

- **Streamer Dashboard**: http://localhost:3000/streamer.html
- **Viewer Dashboard**: http://localhost:3001/viewer.html

## 📊 Streamer Dashboard

The streamer dashboard shows:

- **Network Stats**: Download/upload speeds, latency, connected peers
- **Cache Info**: Cached chunks, cache size, usage percentage
- **Transfer Stats**: Total data transferred
- **Connected Peers**: List of viewers connected via P2P
- **Streaming Status**: 
  - FFmpeg status (running/stopped)
  - Number of segments created
  - Number of chunks cached

## 📺 Viewer Dashboard

The viewer dashboard includes:

- **Video Player**: 
  - Live stream playback
  - Play/Pause controls
  - Quality selection (auto, 720p, etc.)
  - Buffer status and bandwidth display

- **Network Stats**: Similar to streamer
- **Cache Info**: Downloaded chunks and local cache
- **Transfer Stats**: P2P vs HTTP download ratio

## 🎥 Video Streaming Details

### FFmpeg Configuration

The system uses these FFmpeg settings:

- **Codec**: H.264 (libx264) with AAC audio
- **Preset**: veryfast (balance between speed and quality)
- **Bitrate**: 2 Mbps video, 128 kbps audio
- **Segment Duration**: 5 seconds per chunk
- **Format**: HLS (MPEG-TS segments)

### HLS Segments

- Segments are stored in `data/segments/`
- Each segment is ~5 seconds of video
- Playlist (`playlist.m3u8`) is continuously updated
- Old segments are automatically deleted (rolling window)

### P2P Distribution

1. **Streamer**:
   - FFmpeg creates HLS segments
   - Segmenter monitors new segments
   - Each segment is stored as a chunk in cache
   - Chunk IDs are announced to tracker
   - Peers can request chunks via WebRTC

2. **Viewer**:
   - Requests playlist from streamer
   - Downloads chunks (via P2P or HTTP fallback)
   - Serves chunks to local HLS player
   - Shares downloaded chunks with other viewers

## 🔧 Configuration

### Streamer Config (`configs/streamer.yaml`)

```yaml
peer_id: "streamer-001"
room_id: "default-room"
tracker_url: "ws://localhost:8080/ws"
local_api_port: 3000

cache:
  dir: "data/cache"
  max_size: 10737418240  # 10GB

streaming:
  qualities:
    - "720p"
```

### Video Source

Place your video file at `data/source/test.mp4` or modify the path in `cmd/streamer/main.go`:

```go
inputPath := "data/source/your-video.mp4"
```

## 📡 API Endpoints

### Streamer API (port 3000)

- `GET /api/stats` - System statistics (JSON)
- `GET /api/playlist.m3u8` - HLS master playlist
- `GET /api/chunk/{id}` - Get chunk by ID (MPEG-TS segment)
- `WS /ws` - WebSocket for real-time stats

### Viewer API (port 3001)

- Same endpoints as streamer
- Additionally serves downloaded P2P chunks

## 🐛 Troubleshooting

### FFmpeg Not Starting

Check if FFmpeg is installed:
```bash
ffmpeg -version
```

Check if the test video exists:
```bash
ls -lh data/source/test.mp4
```

### Video Not Playing

1. Check browser console for errors (F12)
2. Verify FFmpeg is running in streamer logs
3. Check if playlist is accessible: http://localhost:3000/api/playlist.m3u8
4. Ensure HLS.js library is loaded (check Network tab)

### No Segments Created

1. Check `data/segments/` directory
2. Look for FFmpeg errors in streamer terminal
3. Verify video file is valid:
   ```bash
   ffprobe data/source/test.mp4
   ```

### P2P Not Working

1. Check if tracker is running
2. Verify both streamer and viewer are connected to tracker
3. Check browser console for WebRTC errors
4. For now, HTTP fallback will be used if P2P fails

## 🎯 Next Steps

Current implementation status:

- ✅ FFmpeg streaming
- ✅ HLS segmentation
- ✅ Chunk caching
- ✅ HTTP chunk serving
- ✅ Web player UI
- ⏳ P2P chunk distribution (infrastructure ready)
- ⏳ Viewer chunk requests
- ⏳ Bandwidth optimization

To complete P2P integration:

1. Implement viewer chunk requests via P2P
2. Add HTTP fallback for missing chunks
3. Implement bandwidth-aware quality switching
4. Add chunk prefetching logic

## 📝 File Structure

```
p2p-streaming/
├── data/
│   ├── source/
│   │   └── test.mp4          # Source video
│   ├── segments/             # HLS segments (auto-generated)
│   │   ├── segment_000.ts
│   │   ├── segment_001.ts
│   │   └── playlist.m3u8
│   └── cache/                # P2P chunk cache
├── desktop-app/
│   ├── cmd/
│   │   ├── streamer/         # Streamer application
│   │   └── viewer/           # Viewer application
│   └── internal/
│       └── streaming/        # Streaming modules
│           ├── ffmpeg_streamer.go
│           ├── hls.go
│           └── segmenter.go
├── web/
│   ├── streamer.html         # Streamer UI
│   ├── viewer.html           # Viewer UI
│   └── js/
│       └── player/
│           └── hls-player.js # HLS player module
└── test-streaming.sh         # Test script
```

## 📖 References

- [HLS.js Documentation](https://github.com/video-dev/hls.js/)
- [FFmpeg HLS Guide](https://ffmpeg.org/ffmpeg-formats.html#hls-2)
- [WebRTC Specification](https://webrtc.org/)
