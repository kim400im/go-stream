package transcode

import "sync"

// Pool manages a pool of transcoding workers
type Pool struct {
	workers []*Worker
	queue   *Queue
	mu      sync.Mutex
}

// NewPool creates a new worker pool
func NewPool(numWorkers int) *Pool {
	queue := NewQueue()
	pool := &Pool{
		workers: make([]*Worker, numWorkers),
		queue:   queue,
	}

	for i := 0; i < numWorkers; i++ {
		pool.workers[i] = NewWorker(i, queue)
	}

	return pool
}

// Start starts all workers in the pool
func (p *Pool) Start() {
	for _, worker := range p.workers {
		go worker.Start()
	}
}

// Stop stops all workers in the pool
func (p *Pool) Stop() {
	for _, worker := range p.workers {
		worker.Stop()
	}
}

// Submit submits a job to the pool
func (p *Pool) Submit(job Job) {
	p.queue.Add(job)
}
