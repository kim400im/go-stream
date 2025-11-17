package webrtc

import (
	"github.com/pion/webrtc/v4"
)

// CreateSettingEngine creates a WebRTC SettingEngine with optimized settings
func CreateSettingEngine() webrtc.SettingEngine {
	settingEngine := webrtc.SettingEngine{}
	
	// Enable SCTP Zero Checksum for better performance
	// This reduces CPU usage for data channel communication
	settingEngine.SetSCTPMaxReceiveBufferSize(4 * 1024 * 1024) // 4MB
	
	// Set network type to optimize for local network
	settingEngine.SetNetworkTypes([]webrtc.NetworkType{
		webrtc.NetworkTypeUDP4,
		webrtc.NetworkTypeUDP6,
	})
	
	return settingEngine
}

// CreateAPI creates a WebRTC API with custom settings
func CreateAPI() *webrtc.API {
	settingEngine := CreateSettingEngine()
	
	// Create media engine (not used for data channels but required)
	mediaEngine := &webrtc.MediaEngine{}
	
	// Create API
	api := webrtc.NewAPI(
		webrtc.WithSettingEngine(settingEngine),
		webrtc.WithMediaEngine(mediaEngine),
	)
	
	return api
}

// CreatePeerConnectionConfig creates peer connection configuration
func CreatePeerConnectionConfig() webrtc.Configuration {
	return webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{
					"stun:stun.l.google.com:19302",
					"stun:stun1.l.google.com:19302",
				},
			},
		},
		// Use aggressive ICE candidate gathering
		ICETransportPolicy: webrtc.ICETransportPolicyAll,
	}
}

// DataChannelConfig returns optimized data channel configuration
func DataChannelConfig() *webrtc.DataChannelInit {
	// Ordered = false: Allow out-of-order delivery for better performance
	// MaxRetransmits = 0: No retransmissions for real-time streaming
	ordered := false
	maxRetransmits := uint16(0)
	
	return &webrtc.DataChannelInit{
		Ordered:        &ordered,
		MaxRetransmits: &maxRetransmits,
	}
}

// ReliableDataChannelConfig returns reliable data channel configuration
// Used for control messages that must arrive in order
func ReliableDataChannelConfig() *webrtc.DataChannelInit {
	ordered := true
	
	return &webrtc.DataChannelInit{
		Ordered: &ordered,
	}
}
