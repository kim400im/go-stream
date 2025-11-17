package metrics

import (
	"sync/atomic"
	"time"
)

type Collector struct {
	downloadSpeed   int64
	uploadSpeed     int64
	latency         int64
	peerCount       int32
	downloadedBytes int64
	uploadedBytes   int64
}

func NewCollector() *Collector {
	return &Collector{}
}

func (c *Collector) RecordDownload(bytes int64, duration time.Duration) {
	atomic.AddInt64(&c.downloadedBytes, bytes)
	if duration > 0 {
		speed := int64(float64(bytes) / duration.Seconds())
		atomic.StoreInt64(&c.downloadSpeed, speed)
	}
}

func (c *Collector) RecordUpload(bytes int64, duration time.Duration) {
	atomic.AddInt64(&c.uploadedBytes, bytes)
	if duration > 0 {
		speed := int64(float64(bytes) / duration.Seconds())
		atomic.StoreInt64(&c.uploadSpeed, speed)
	}
}

func (c *Collector) SetLatency(latency int64) {
	atomic.StoreInt64(&c.latency, latency)
}

func (c *Collector) SetPeerCount(count int) {
	atomic.StoreInt32(&c.peerCount, int32(count))
}

func (c *Collector) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"download_speed":   atomic.LoadInt64(&c.downloadSpeed),
		"upload_speed":     atomic.LoadInt64(&c.uploadSpeed),
		"latency":          atomic.LoadInt64(&c.latency),
		"peer_count":       atomic.LoadInt32(&c.peerCount),
		"downloaded_bytes": atomic.LoadInt64(&c.downloadedBytes),
		"uploaded_bytes":   atomic.LoadInt64(&c.uploadedBytes),
	}
}
