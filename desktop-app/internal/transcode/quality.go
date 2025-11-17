package transcode

// Quality settings for different video qualities
type Quality struct {
	Name       string
	Resolution string
	Bitrate    int
	FPS        int
}

var (
	// Quality1080p represents 1080p quality settings
	Quality1080p = Quality{
		Name:       "1080p",
		Resolution: "1920x1080",
		Bitrate:    5000000, // 5 Mbps
		FPS:        30,
	}

	// Quality720p represents 720p quality settings
	Quality720p = Quality{
		Name:       "720p",
		Resolution: "1280x720",
		Bitrate:    2500000, // 2.5 Mbps
		FPS:        30,
	}

	// Quality480p represents 480p quality settings
	Quality480p = Quality{
		Name:       "480p",
		Resolution: "854x480",
		Bitrate:    1000000, // 1 Mbps
		FPS:        30,
	}
)

// GetQuality returns quality settings by name
func GetQuality(name string) *Quality {
	switch name {
	case "1080p":
		return &Quality1080p
	case "720p":
		return &Quality720p
	case "480p":
		return &Quality480p
	default:
		return &Quality720p // default to 720p
	}
}
