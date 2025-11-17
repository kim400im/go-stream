package webrtc

import (
	"encoding/json"
	"errors"
	"sync"

	"github.com/pion/webrtc/v4"
	"p2p-streaming/desktop-app/pkg/utils"
)

var (
	ErrDataChannelClosed = errors.New("data channel is closed")
	ErrDataChannelNotOpen = errors.New("data channel not open")
)

// DataChannel wraps a WebRTC data channel
type DataChannel struct {
	dc          *webrtc.DataChannel
	onOpen      func()
	onClose     func()
	onError     func(error)
	onMessage   func([]byte)
	sendQueue   chan []byte
	mu          sync.RWMutex
	closed      bool
}

// NewDataChannel creates a new data channel wrapper
func NewDataChannel(dc *webrtc.DataChannel) *DataChannel {
	channel := &DataChannel{
		dc:        dc,
		sendQueue: make(chan []byte, 1024),
	}
	
	channel.setupHandlers()
	
	// Start send loop
	go channel.sendLoop()
	
	return channel
}

// setupHandlers sets up data channel event handlers
func (dc *DataChannel) setupHandlers() {
	// On open handler
	dc.dc.OnOpen(func() {
		utils.Info("Data channel opened: %s", dc.Label())
		if dc.onOpen != nil {
			dc.onOpen()
		}
	})
	
	// On close handler
	dc.dc.OnClose(func() {
		utils.Info("Data channel closed: %s", dc.Label())
		dc.handleClose()
		if dc.onClose != nil {
			dc.onClose()
		}
	})
	
	// On error handler
	dc.dc.OnError(func(err error) {
		utils.Error("Data channel error on %s: %v", dc.Label(), err)
		if dc.onError != nil {
			dc.onError(err)
		}
	})
	
	// On message handler
	dc.dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		if dc.onMessage != nil {
			dc.onMessage(msg.Data)
		}
	})
}

// Send sends data through the channel
func (dc *DataChannel) Send(data []byte) error {
	dc.mu.RLock()
	defer dc.mu.RUnlock()
	
	if dc.closed {
		return ErrDataChannelClosed
	}
	
	// Queue the data for sending
	select {
	case dc.sendQueue <- data:
		return nil
	default:
		return errors.New("send queue full")
	}
}

// SendJSON sends JSON data
func (dc *DataChannel) SendJSON(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return dc.Send(data)
}

// SendText sends text data
func (dc *DataChannel) SendText(text string) error {
	return dc.Send([]byte(text))
}

// sendLoop processes the send queue
func (dc *DataChannel) sendLoop() {
	for data := range dc.sendQueue {
		if dc.IsClosed() {
			break
		}
		
		// Wait until channel is open
		if dc.ReadyState() != webrtc.DataChannelStateOpen {
			continue
		}
		
		if err := dc.dc.Send(data); err != nil {
			utils.Error("Failed to send data on %s: %v", dc.Label(), err)
			if dc.onError != nil {
				dc.onError(err)
			}
		}
	}
}

// OnOpen sets the open callback
func (dc *DataChannel) OnOpen(handler func()) {
	dc.onOpen = handler
}

// OnClose sets the close callback
func (dc *DataChannel) OnClose(handler func()) {
	dc.onClose = handler
}

// OnError sets the error callback
func (dc *DataChannel) OnError(handler func(error)) {
	dc.onError = handler
}

// OnMessage sets the message callback
func (dc *DataChannel) OnMessage(handler func([]byte)) {
	dc.onMessage = handler
}

// Close closes the data channel
func (dc *DataChannel) Close() error {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	
	if dc.closed {
		return nil
	}
	
	dc.closed = true
	close(dc.sendQueue)
	
	if dc.dc != nil {
		return dc.dc.Close()
	}
	
	return nil
}

// handleClose handles data channel close
func (dc *DataChannel) handleClose() {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	
	if !dc.closed {
		dc.closed = true
		close(dc.sendQueue)
	}
}

// Label returns the data channel label
func (dc *DataChannel) Label() string {
	return dc.dc.Label()
}

// ReadyState returns the data channel state
func (dc *DataChannel) ReadyState() webrtc.DataChannelState {
	return dc.dc.ReadyState()
}

// IsClosed returns whether the channel is closed
func (dc *DataChannel) IsClosed() bool {
	dc.mu.RLock()
	defer dc.mu.RUnlock()
	return dc.closed
}

// IsOpen returns whether the channel is open
func (dc *DataChannel) IsOpen() bool {
	return dc.ReadyState() == webrtc.DataChannelStateOpen && !dc.IsClosed()
}

// BufferedAmount returns the number of bytes buffered
func (dc *DataChannel) BufferedAmount() uint64 {
	return dc.dc.BufferedAmount()
}

// ID returns the data channel ID
func (dc *DataChannel) ID() *uint16 {
	return dc.dc.ID()
}
