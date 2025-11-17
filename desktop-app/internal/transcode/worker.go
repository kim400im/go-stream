package transcode

import (
	"time"
)

// Worker processes transcoding jobs from a queue
type Worker struct {
	id      int
	queue   *Queue
	encoder *FFmpegEncoder
	running bool
}

// NewWorker creates a new transcoding worker
func NewWorker(id int, queue *Queue) *Worker {
	return &Worker{
		id:      id,
		queue:   queue,
		encoder: NewFFmpegEncoder(),
		running: false,
	}
}

// Start starts the worker
func (w *Worker) Start() {
	w.running = true

	for w.running {
		job := w.queue.GetNext()
		if job == nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}

		// Process job
		w.processJob(job)
	}
}

// Stop stops the worker
func (w *Worker) Stop() {
	w.running = false
}

func (w *Worker) processJob(job *Job) {
	// Transcode the video
	_ = w.encoder.Transcode(job.InputPath, job.OutputPath, job.Quality)
	job.Status = "completed"
}
