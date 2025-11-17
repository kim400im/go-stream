# 🚀 Quick Start Guide

Get your P2P streaming system running in 3 minutes!

## Prerequisites Check

```bash
# Check if everything is ready
./test-streaming.sh
```

This will verify:
- ✅ FFmpeg is installed
- ✅ Go is installed  
- ✅ Test video exists
- ✅ All components build successfully

## Running the System

### Option 1: One-Line Setup (Automated Build)

```bash
# Build everything
./test-streaming.sh
```

Then follow the instructions to run in separate terminals.

### Option 2: Manual Commands

**Terminal 1 - Tracker Server:**
```bash
./bin/tracker
```
Expected output:
```
🚀 Starting WebRTC Signaling Server
🌐 WebSocket server listening on :8080
```

**Terminal 2 - Streamer:**
```bash
./bin/streamer
```
Expected output:
```
🎥 Starting P2P Streamer
🎬 Initializing FFmpeg streamer...
▶️  Starting FFmpeg process...
✅ FFmpeg streamer started (PID: xxxx)
✅ Streamer started!
🌐 Open http://localhost:3000
```

**Terminal 3 - Viewer:**
```bash
./bin/viewer
```
Expected output:
```
📺 Starting P2P Viewer
✅ Viewer started!
🌐 Open http://localhost:3001
```

## Opening the Web Interface

1. **Streamer Dashboard:**
   - Open: http://localhost:3000/streamer.html
   - You should see:
     - FFmpeg status: 🟢 실행 중
     - Segments being created
     - Network stats updating

2. **Viewer Dashboard:**
   - Open: http://localhost:3001/viewer.html
   - Click the **▶️ 재생** button
   - Video should start playing!

## What to Expect

### Streamer Side
- FFmpeg automatically starts encoding `data/source/test.mp4`
- HLS segments appear in `data/segments/`
- Segments are cached and announced to tracker
- Real-time stats update every second

### Viewer Side
- Video player loads the HLS playlist
- Chunks download (currently via HTTP, P2P coming soon)
- Video plays with adaptive quality
- Buffer and bandwidth stats displayed

## Common Issues

### "Failed to load config"
Create config file:
```bash
mkdir -p configs
# Use the default configs from the repository
```

### "FFmpeg not found"
Install FFmpeg:
```bash
# Ubuntu/Debian
sudo apt install ffmpeg

# macOS
brew install ffmpeg
```

### "Test video not found"
The test video should have been created automatically. If not:
```bash
# Create a test video (30 seconds, 1.5MB)
ffmpeg -f lavfi -i testsrc=duration=30:size=1280x720:rate=30 \
       -f lavfi -i sine=frequency=1000:duration=30 \
       -pix_fmt yuv420p -c:v libx264 -b:v 500k \
       -c:a aac -b:a 128k data/source/test.mp4
```

### Video doesn't play
1. Check browser console (F12) for errors
2. Verify FFmpeg is running in streamer terminal
3. Check playlist: http://localhost:3000/api/playlist.m3u8
4. Ensure no firewall blocking ports 3000/3001/8080

## Next: Customize

### Use Your Own Video

Replace the test video:
```bash
cp /path/to/your/video.mp4 data/source/test.mp4
# Restart the streamer
```

### Change Ports

Edit `configs/streamer.yaml` and `configs/viewer.yaml`:
```yaml
local_api_port: 3000  # Change this
```

### Adjust Video Quality

Edit `desktop-app/cmd/streamer/main.go`:
```go
segmentTime := 5  // Segment duration (seconds)
```

FFmpeg settings in `internal/streaming/ffmpeg_streamer.go`:
```go
"-b:v", "2M",      // Video bitrate
"-b:a", "128k",    // Audio bitrate
```

## Testing the Full Stack

1. ✅ Start tracker → Should see "WebSocket server listening"
2. ✅ Start streamer → Should see FFmpeg output and segment creation
3. ✅ Open streamer dashboard → Should see stats updating
4. ✅ Start viewer → Should connect to tracker
5. ✅ Open viewer dashboard → Should see video player
6. ✅ Click play → Video should start playing!

## Performance Tips

- **Low latency**: Reduce segment time to 2-3 seconds
- **Better quality**: Increase bitrate (e.g., "-b:v", "5M")
- **More viewers**: Increase cache size in config
- **Network issues**: Check firewall/NAT settings for WebRTC

## Getting Help

See detailed documentation:
- Full guide: `STREAMING.md`
- Architecture: Check the README.md
- Code: All streaming code is in `desktop-app/internal/streaming/`

## Ready to Go!

Your P2P streaming system is now running! 🎉

The basic flow is working:
- ✅ Video encoding (FFmpeg)
- ✅ Segmentation (HLS)
- ✅ Caching (Local storage)
- ✅ HTTP serving (API endpoints)
- ✅ Web playback (HLS.js player)

Next phase will add:
- 🔄 Full P2P chunk distribution
- 🔄 Viewer-to-viewer sharing
- 🔄 Bandwidth optimization
