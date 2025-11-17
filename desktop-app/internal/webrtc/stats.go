package webrtc

import (
	"time"

	"github.com/pion/webrtc/v4"
)

// ConnectionStats contains WebRTC connection statistics
type ConnectionStats struct {
	PeerID          string
	State           string
	BytesSent       uint64
	BytesReceived   uint64
	PacketsSent     uint64
	PacketsReceived uint64
	PacketsLost     uint64
	RTT             float64 // milliseconds
	Jitter          float64 // milliseconds
	Timestamp       time.Time
}

// GetConnectionStats retrieves statistics from a peer connection
func GetConnectionStats(pc *PeerConnection) (*ConnectionStats, error) {
	report, err := pc.GetStats()
	if err != nil {
		return nil, err
	}

	stats := &ConnectionStats{
		PeerID:    pc.ID,
		State:     pc.State().String(),
		Timestamp: time.Now(),
	}

	// Parse stats report
	for _, stat := range report {
		switch s := stat.(type) {
		case *webrtc.TransportStats:
			stats.BytesSent = s.BytesSent
			stats.BytesReceived = s.BytesReceived
			stats.PacketsSent = uint64(s.PacketsSent)
			stats.PacketsReceived = uint64(s.PacketsReceived)

		case *webrtc.InboundRTPStreamStats:
			stats.PacketsLost = uint64(s.PacketsLost)
			stats.Jitter = s.Jitter

		case *webrtc.RemoteInboundRTPStreamStats:
			if s.RoundTripTime > 0 {
				stats.RTT = s.RoundTripTime * 1000 // Convert to ms
			}
		}
	}

	return stats, nil
}

// CalculateBandwidth calculates bandwidth from two stat snapshots
func CalculateBandwidth(before, after *ConnectionStats) (uploadBps, downloadBps int64) {
	duration := after.Timestamp.Sub(before.Timestamp).Seconds()
	if duration <= 0 {
		return 0, 0
	}

	bytesSent := int64(after.BytesSent - before.BytesSent)
	bytesReceived := int64(after.BytesReceived - before.BytesReceived)

	uploadBps = int64(float64(bytesSent) / duration)
	downloadBps = int64(float64(bytesReceived) / duration)

	return
}

// CalculatePacketLoss calculates packet loss percentage
func CalculatePacketLoss(stats *ConnectionStats) float64 {
	totalPackets := stats.PacketsReceived + stats.PacketsLost
	if totalPackets == 0 {
		return 0
	}

	return float64(stats.PacketsLost) / float64(totalPackets) * 100
}

// IsHealthy checks if connection is healthy
func IsHealthy(stats *ConnectionStats) bool {
	if stats.State != "connected" {
		return false
	}

	// Check packet loss
	if CalculatePacketLoss(stats) > 5.0 {
		return false
	}

	// Check RTT
	if stats.RTT > 500 {
		return false
	}

	return true
}
