package report

import "time"

// Result represents the result of an HTTP request
type Result struct {
	StatusCode int
	Duration   time.Duration
	Error      error
}

// Report represents the final load test report
type Report struct {
	TotalRequests      int
	SuccessfulRequests int
	TotalTime          time.Duration
	StatusDistribution map[int]int
	Errors             []error
}

// NewReport creates a new Report instance
func NewReport(totalRequests int) *Report {
	return &Report{
		TotalRequests:      totalRequests,
		StatusDistribution: make(map[int]int),
		Errors:             make([]error, 0),
	}
}

// AddResult adds a result to the report
func (r *Report) AddResult(result Result) {
	if result.Error != nil {
		r.Errors = append(r.Errors, result.Error)
	} else {
		r.StatusDistribution[result.StatusCode]++
		if result.StatusCode == 200 {
			r.SuccessfulRequests++
		}
	}
}

// GetSuccessRate returns the success rate as a percentage
func (r *Report) GetSuccessRate() float64 {
	if r.TotalRequests == 0 {
		return 0.0
	}
	return float64(r.SuccessfulRequests) / float64(r.TotalRequests) * 100
}
