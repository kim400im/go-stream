package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// GeneratePeerID generates a unique peer ID
func GeneratePeerID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// HashData computes SHA256 hash of data
func HashData(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// VerifyHash verifies data against hash
func VerifyHash(data []byte, expectedHash string) bool {
	actualHash := HashData(data)
	return actualHash == expectedHash
}

// GenerateRoomID generates a room ID from stream name
func GenerateRoomID(streamName string) string {
	hash := sha256.Sum256([]byte(streamName))
	return hex.EncodeToString(hash[:16])
}

// ShortID returns a short version of peer ID for display
func ShortID(id string) string {
	if len(id) <= 8 {
		return id
	}
	return id[:8]
}

// FormatBytes formats bytes to human-readable string
func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// FormatBitrate formats bitrate to human-readable string
func FormatBitrate(bytesPerSec int64) string {
	bitsPerSec := bytesPerSec * 8
	const unit = 1000
	if bitsPerSec < unit {
		return fmt.Sprintf("%d bps", bitsPerSec)
	}
	div, exp := int64(unit), 0
	for n := bitsPerSec / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cbps", float64(bitsPerSec)/float64(div), "KMGTPE"[exp])
}
