package scraper

import (
	"context"
	"sync"

	"github.com/bhargav59/concurrent-web-scrapper/internal/parser"
	"github.com/bhargav59/concurrent-web-scrapper/pkg/logger"
)

// Job represents a scraping job
type Job struct {
	URL string
}

// Worker represents a scraper worker
type Worker struct {
	id         int
	client     *HTTPClient
	parser     *parser.Parser
	log        *logger.Logger
	checkRobot func(string) bool
}

// WorkerPool manages a pool of concurrent workers
type WorkerPool struct {
	workers    int
	jobs       chan Job
	results    chan *parser.Result
	wg         sync.WaitGroup
	client     *HTTPClient
	parser     *parser.Parser
	log        *logger.Logger
	checkRobot func(string) bool
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(numWorkers int, client *HTTPClient, p *parser.Parser, log *logger.Logger, checkRobot func(string) bool) *WorkerPool {
	return &WorkerPool{
		workers:    numWorkers,
		jobs:       make(chan Job, numWorkers*2),
		results:    make(chan *parser.Result, numWorkers*2),
		client:     client,
		parser:     p,
		log:        log,
		checkRobot: checkRobot,
	}
}

// Start starts the worker pool
func (wp *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < wp.workers; i++ {
		wp.wg.Add(1)
		go wp.worker(ctx, i)
	}
}

// Submit submits a job to the pool
func (wp *WorkerPool) Submit(job Job) {
	wp.jobs <- job
}

// Results returns the results channel
func (wp *WorkerPool) Results() <-chan *parser.Result {
	return wp.results
}

// Close closes the jobs channel and waits for workers to finish
func (wp *WorkerPool) Close() {
	close(wp.jobs)
	wp.wg.Wait()
	close(wp.results)
}

// worker is the main worker goroutine
func (wp *WorkerPool) worker(ctx context.Context, id int) {
	defer wp.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-wp.jobs:
			if !ok {
				return
			}
			wp.processJob(ctx, id, job)
		}
	}
}

// processJob processes a single scraping job
func (wp *WorkerPool) processJob(ctx context.Context, workerID int, job Job) {
	wp.log.Debug("Worker %d: Processing %s", workerID, job.URL)

	// Check robots.txt if enabled
	if wp.checkRobot != nil && !wp.checkRobot(job.URL) {
		wp.log.Warn("Worker %d: URL blocked by robots.txt: %s", workerID, job.URL)
		wp.results <- &parser.Result{
			URL:   job.URL,
			Error: "blocked by robots.txt",
		}
		wp.log.IncrementFailed()
		return
	}

	// Fetch the page
	resp, err := wp.client.Get(ctx, job.URL)
	if err != nil {
		wp.log.Error("Worker %d: Failed to fetch %s: %v", workerID, job.URL, err)
		result := &parser.Result{
			URL:   job.URL,
			Error: err.Error(),
		}
		if resp != nil {
			result.StatusCode = resp.StatusCode
		}
		wp.results <- result
		wp.log.IncrementFailed()
		return
	}

	// Parse the content
	result, err := wp.parser.Parse(resp.Body, job.URL)
	if err != nil {
		wp.log.Error("Worker %d: Failed to parse %s: %v", workerID, job.URL, err)
		wp.results <- &parser.Result{
			URL:        job.URL,
			StatusCode: resp.StatusCode,
			Error:      err.Error(),
		}
		wp.log.IncrementFailed()
		return
	}

	result.StatusCode = resp.StatusCode
	result.ContentType = resp.ContentType

	wp.log.Debug("Worker %d: Successfully scraped %s", workerID, job.URL)
	wp.results <- result
	wp.log.IncrementSuccess()
}
