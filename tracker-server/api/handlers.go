package api

import (
	"encoding/json"
	"net/http"
	
	"p2p-streaming/tracker-server/internal/signaling"
	"p2p-streaming/tracker-server/internal/tracker"
	"p2p-streaming/tracker-server/internal/metrics"
)

// Handler holds dependencies
type Handler struct {
	signalingServer *signaling.Server
	tracker         *tracker.Tracker
	metricsCollector *metrics.Collector
}

// NewHandler creates a new handler
func NewHandler(
	signalingServer *signaling.Server,
	tracker *tracker.Tracker,
	metricsCollector *metrics.Collector,
) *Handler {
	return &Handler{
		signalingServer:  signalingServer,
		tracker:          tracker,
		metricsCollector: metricsCollector,
	}
}

// HandleStats returns current statistics
func (h *Handler) HandleStats(w http.ResponseWriter, r *http.Request) {
	stats := h.tracker.GetStats()
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// HandleMetrics returns metrics history
func (h *Handler) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	latest := h.metricsCollector.GetLatest()
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(latest)
}

// HandleHealth returns health check
func (h *Handler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}
