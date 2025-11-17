package metrics

import (
	"time"
)

// Reporter handles metrics reporting and aggregation
type Reporter struct {
	collector        *Collector
	bandwidthMonitor *BandwidthMonitor
	latencyTracker   *LatencyTracker
}

// NewReporter creates a new metrics reporter
func NewReporter(collector *Collector) *Reporter {
	return &Reporter{
		collector:        collector,
		bandwidthMonitor: NewBandwidthMonitor(60), // 60 samples window
		latencyTracker:   NewLatencyTracker(60),   // 60 samples window
	}
}

// RecordMetrics records all metrics
func (r *Reporter) RecordMetrics(downloadBytes, uploadBytes int64, latency time.Duration) {
	r.collector.RecordDownload(downloadBytes, time.Second)
	r.collector.RecordUpload(uploadBytes, time.Second)
	r.collector.SetLatency(latency.Milliseconds())

	if downloadBytes > 0 {
		r.bandwidthMonitor.RecordDownload(downloadBytes)
	}
	if uploadBytes > 0 {
		r.bandwidthMonitor.RecordUpload(uploadBytes)
	}
	if latency > 0 {
		r.latencyTracker.RecordLatency(latency)
	}
}

// GetReport returns a comprehensive metrics report
func (r *Reporter) GetReport() map[string]interface{} {
	stats := r.collector.GetStats()
	stats["avg_download_bw"] = r.bandwidthMonitor.GetAverageDownload()
	stats["avg_upload_bw"] = r.bandwidthMonitor.GetAverageUpload()
	stats["avg_latency_ms"] = r.latencyTracker.GetAverageLatency().Milliseconds()
	stats["min_latency_ms"] = r.latencyTracker.GetMinLatency().Milliseconds()
	stats["max_latency_ms"] = r.latencyTracker.GetMaxLatency().Milliseconds()

	return stats
}

// Reset resets all metrics
func (r *Reporter) Reset() {
	r.bandwidthMonitor.Reset()
	r.latencyTracker.Reset()
}
