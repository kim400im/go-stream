#!/bin/bash

# P2P Streaming Test Script
# This script helps test the complete streaming flow

set -e

echo "=========================================="
echo "P2P Streaming System Test"
echo "=========================================="
echo ""

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Check prerequisites
echo "🔍 Checking prerequisites..."

# Check FFmpeg
if ! command -v ffmpeg &> /dev/null; then
    echo -e "${RED}❌ FFmpeg not found. Please install FFmpeg first.${NC}"
    exit 1
fi
echo -e "${GREEN}✅ FFmpeg found: $(ffmpeg -version | head -1)${NC}"

# Check test video
if [ ! -f "data/source/test.mp4" ]; then
    echo -e "${RED}❌ Test video not found at data/source/test.mp4${NC}"
    exit 1
fi
echo -e "${GREEN}✅ Test video found: $(ls -lh data/source/test.mp4 | awk '{print $5}')${NC}"

# Check Go installation
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go not found. Please install Go first.${NC}"
    exit 1
fi
echo -e "${GREEN}✅ Go found: $(go version)${NC}"

echo ""
echo "=========================================="
echo "Building Components..."
echo "=========================================="

# Build tracker
echo "🔨 Building tracker server..."
cd tracker-server
go build -o ../bin/tracker main.go
cd ..
echo -e "${GREEN}✅ Tracker built${NC}"

# Build streamer
echo "🔨 Building streamer..."
cd desktop-app
go build -o ../bin/streamer cmd/streamer/main.go
cd ..
echo -e "${GREEN}✅ Streamer built${NC}"

# Build viewer
echo "🔨 Building viewer..."
cd desktop-app
go build -o ../bin/viewer cmd/viewer/main.go
cd ..
echo -e "${GREEN}✅ Viewer built${NC}"

echo ""
echo "=========================================="
echo "Preparing Directories..."
echo "=========================================="

# Create necessary directories
mkdir -p data/segments
mkdir -p data/cache
mkdir -p logs

echo -e "${GREEN}✅ Directories ready${NC}"

echo ""
echo "=========================================="
echo "🚀 Starting Components..."
echo "=========================================="
echo ""
echo -e "${YELLOW}To test the system, run these commands in separate terminals:${NC}"
echo ""
echo -e "${GREEN}Terminal 1 - Tracker:${NC}"
echo "  cd $(pwd) && ./bin/tracker"
echo ""
echo -e "${GREEN}Terminal 2 - Streamer:${NC}"
echo "  cd $(pwd) && ./bin/streamer"
echo ""
echo -e "${GREEN}Terminal 3 - Viewer:${NC}"
echo "  cd $(pwd) && ./bin/viewer"
echo ""
echo -e "${YELLOW}Then open in your browser:${NC}"
echo "  Streamer: http://localhost:3000/streamer.html"
echo "  Viewer:   http://localhost:3001/viewer.html"
echo ""
echo "=========================================="
echo "📖 Quick Test Guide"
echo "=========================================="
echo ""
echo "1. Start the tracker (Terminal 1)"
echo "2. Start the streamer (Terminal 2)"
echo "   - FFmpeg will start automatically"
echo "   - Check http://localhost:3000/streamer.html for stats"
echo "3. Start the viewer (Terminal 3)"
echo "   - Open http://localhost:3001/viewer.html"
echo "   - Click '재생' button to start playback"
echo ""
echo -e "${GREEN}✅ Build complete! Ready to test.${NC}"
echo ""
