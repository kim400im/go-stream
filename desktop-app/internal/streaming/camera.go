package streaming

// Camera handles camera/screen capture functionality
// Currently not implemented - placeholder for future development

// CameraCapture handles camera capture
type CameraCapture struct {
	deviceID string
}

// NewCameraCapture creates a new camera capture instance
func NewCameraCapture(deviceID string) *CameraCapture {
	return &CameraCapture{
		deviceID: deviceID,
	}
}

// Start starts camera capture (not yet implemented)
func (c *CameraCapture) Start() error {
	return ErrNotImplemented
}

// Stop stops camera capture
func (c *CameraCapture) Stop() error {
	return nil
}
