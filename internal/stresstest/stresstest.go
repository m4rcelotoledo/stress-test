package stresstest

import (
	"net/http"
	"sync"
	"time"

	"stress-test/pkg/report"
)

// Config represents the load test configuration
type Config struct {
	URL         string
	Requests    int
	Concurrency int
}

// StressTester represents the load test executor
type StressTester struct {
	client *http.Client
}

// NewStressTester creates a new StressTester instance
func NewStressTester() *StressTester {
	return &StressTester{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Execute runs the load test
func (st *StressTester) Execute(config Config) *report.Report {
	startTime := time.Now()

	// Adjust concurrency if necessary
	if config.Concurrency > config.Requests {
		config.Concurrency = config.Requests
	}

	// Channels to distribute work and collect results
	jobs := make(chan int, config.Requests)
	results := make(chan report.Result, config.Requests)

	// Initialize report
	report := report.NewReport(config.Requests)

	// Create workers
	var wg sync.WaitGroup
	for i := 0; i < config.Concurrency; i++ {
		wg.Add(1)
		go st.worker(config.URL, jobs, results, &wg)
	}

	// Distribute jobs
	go func() {
		for i := 0; i < config.Requests; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	// Collect results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Process results
	for result := range results {
		report.AddResult(result)
	}

	report.TotalTime = time.Since(startTime)
	return report
}

// worker executes HTTP requests
func (st *StressTester) worker(url string, jobs <-chan int, results chan<- report.Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for range jobs {
		start := time.Now()

		resp, err := st.client.Get(url)
		duration := time.Since(start)

		if err != nil {
			results <- report.Result{
				StatusCode: 0,
				Duration:   duration,
				Error:      err,
			}
			continue
		}

		results <- report.Result{
			StatusCode: resp.StatusCode,
			Duration:   duration,
			Error:      nil,
		}

		resp.Body.Close()
	}
}
