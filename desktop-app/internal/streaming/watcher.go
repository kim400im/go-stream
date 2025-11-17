package streaming

import (
	"path/filepath"
)

// Watcher watches for new video files
// Currently not implemented - placeholder for future development

// FileWatcher watches a directory for new video files
type FileWatcher struct {
	watchDir string
}

// NewFileWatcher creates a new file watcher
func NewFileWatcher(watchDir string) *FileWatcher {
	return &FileWatcher{
		watchDir: watchDir,
	}
}

// Watch starts watching for files (not yet implemented)
func (fw *FileWatcher) Watch(callback func(string)) error {
	return ErrNotImplemented
}

// Stop stops the file watcher
func (fw *FileWatcher) Stop() error {
	return nil
}

// getVideoFiles gets all video files in directory
func (fw *FileWatcher) getVideoFiles() ([]string, error) {
	pattern := filepath.Join(fw.watchDir, "*.mp4")
	return filepath.Glob(pattern)
}
