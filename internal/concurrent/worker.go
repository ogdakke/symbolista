package concurrent

import (
	"runtime"

	"github.com/ogdakke/symbolista/internal/domain"
	"github.com/ogdakke/symbolista/internal/logger"
	"github.com/ogdakke/symbolista/internal/processor"
)

func NewWorkerPool(workerCount int, jobBufferSize int, processor *processor.FileProcessor) *WorkerPool {
	if workerCount <= 0 {
		workerCount = runtime.NumCPU()
	}

	return &WorkerPool{
		workerCount: workerCount,
		jobs:        make(chan domain.FileJob, jobBufferSize),
		results:     make(chan domain.CharCountResult, jobBufferSize),
		done:        make(chan bool),
		workers:     make([]*Worker, workerCount),
		processor:   processor,
	}
}

func (wp *WorkerPool) Start() {
	logger.Debug("Starting worker pool", "workers", wp.workerCount)

	for i := 0; i < wp.workerCount; i++ {
		wp.wg.Add(1)
		wp.workers[i] = &Worker{
			fileCount: 0,
		}
		go wp.worker(i)
	}

	go func() {
		wp.wg.Wait()
		close(wp.results)
		wp.done <- true
	}()
}

func (wp *WorkerPool) AddJob(job domain.FileJob) {
	wp.jobs <- job
}

func (wp *WorkerPool) Jobs() chan<- domain.FileJob {
	return wp.jobs
}

func (wp *WorkerPool) CloseJobs() {
	close(wp.jobs)
}

func (wp *WorkerPool) Results() <-chan domain.CharCountResult {
	return wp.results
}

func (wp *WorkerPool) Done() <-chan bool {
	return wp.done
}

func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()

	logger.Trace("Worker started", "worker_id", id)

	for job := range wp.jobs {
		result := wp.processFile(job, id)
		wp.results <- result
	}

	logger.Trace("Worker finished", "worker_id", id)
	logger.Info("Worker processed files", "id", id, "count", wp.workers[id].fileCount)
}

func (wp *WorkerPool) processFile(job domain.FileJob, workerID int) domain.CharCountResult {
	worker := wp.workers[workerID]
	logger.Trace("Processing file", "path", job.Path, "worker_id", workerID, "size", len(job.Content))

	result := wp.processor.ProcessFileContent(job)
	worker.fileCount++

	return result
}
