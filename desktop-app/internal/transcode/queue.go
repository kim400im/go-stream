package transcode

import "sync"

// Queue manages transcoding job queue
type Queue struct {
	jobs []Job
	mu   sync.Mutex
}

// Job represents a transcoding job
type Job struct {
	ID         string
	InputPath  string
	OutputPath string
	Quality    string
	Status     string
}

// NewQueue creates a new transcoding queue
func NewQueue() *Queue {
	return &Queue{
		jobs: make([]Job, 0),
	}
}

// Add adds a job to the queue
func (q *Queue) Add(job Job) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs = append(q.jobs, job)
}

// GetNext returns the next job from the queue
func (q *Queue) GetNext() *Job {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.jobs) == 0 {
		return nil
	}

	job := q.jobs[0]
	q.jobs = q.jobs[1:]
	return &job
}
