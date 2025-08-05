package report

import (
	"errors"
	"testing"
	"time"
)

func TestNewReport(t *testing.T) {
	report := NewReport(100)

	if report.TotalRequests != 100 {
		t.Errorf("Expected TotalRequests to be 100, got %d", report.TotalRequests)
	}

	if report.SuccessfulRequests != 0 {
		t.Errorf("Expected SuccessfulRequests to be 0, got %d", report.SuccessfulRequests)
	}

	if len(report.StatusDistribution) != 0 {
		t.Errorf("Expected StatusDistribution to be empty, got %d items", len(report.StatusDistribution))
	}

	if len(report.Errors) != 0 {
		t.Errorf("Expected Errors to be empty, got %d items", len(report.Errors))
	}
}

func TestAddResult_Success(t *testing.T) {
	report := NewReport(10)

	result := Result{
		StatusCode: 200,
		Duration:   time.Millisecond * 100,
		Error:      nil,
	}

	report.AddResult(result)

	if report.SuccessfulRequests != 1 {
		t.Errorf("Expected SuccessfulRequests to be 1, got %d", report.SuccessfulRequests)
	}

	if report.StatusDistribution[200] != 1 {
		t.Errorf("Expected StatusDistribution[200] to be 1, got %d", report.StatusDistribution[200])
	}
}

func TestAddResult_Error(t *testing.T) {
	report := NewReport(10)

	result := Result{
		StatusCode: 0,
		Duration:   time.Millisecond * 100,
		Error:      errors.New("connection timeout"),
	}

	report.AddResult(result)

	if report.SuccessfulRequests != 0 {
		t.Errorf("Expected SuccessfulRequests to be 0, got %d", report.SuccessfulRequests)
	}

	if len(report.Errors) != 1 {
		t.Errorf("Expected 1 error, got %d", len(report.Errors))
	}
}

func TestAddResult_Non200Status(t *testing.T) {
	report := NewReport(10)

	result := Result{
		StatusCode: 404,
		Duration:   time.Millisecond * 100,
		Error:      nil,
	}

	report.AddResult(result)

	if report.SuccessfulRequests != 0 {
		t.Errorf("Expected SuccessfulRequests to be 0, got %d", report.SuccessfulRequests)
	}

	if report.StatusDistribution[404] != 1 {
		t.Errorf("Expected StatusDistribution[404] to be 1, got %d", report.StatusDistribution[404])
	}
}

func TestGetSuccessRate(t *testing.T) {
	tests := []struct {
		name          string
		totalRequests int
		successful    int
		expectedRate  float64
	}{
		{
			name:          "100% success rate",
			totalRequests: 10,
			successful:    10,
			expectedRate:  100.0,
		},
		{
			name:          "50% success rate",
			totalRequests: 10,
			successful:    5,
			expectedRate:  50.0,
		},
		{
			name:          "0% success rate",
			totalRequests: 10,
			successful:    0,
			expectedRate:  0.0,
		},
		{
			name:          "0 total requests",
			totalRequests: 0,
			successful:    0,
			expectedRate:  0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := NewReport(tt.totalRequests)
			report.SuccessfulRequests = tt.successful

			rate := report.GetSuccessRate()
			if rate != tt.expectedRate {
				t.Errorf("Expected success rate %.2f%%, got %.2f%%", tt.expectedRate, rate)
			}
		})
	}
}

func TestMultipleResults(t *testing.T) {
	report := NewReport(5)

	results := []Result{
		{StatusCode: 200, Duration: time.Millisecond * 100, Error: nil},
		{StatusCode: 200, Duration: time.Millisecond * 150, Error: nil},
		{StatusCode: 404, Duration: time.Millisecond * 200, Error: nil},
		{StatusCode: 500, Duration: time.Millisecond * 300, Error: nil},
		{StatusCode: 0, Duration: time.Millisecond * 50, Error: errors.New("timeout")},
	}

	for _, result := range results {
		report.AddResult(result)
	}

	if report.SuccessfulRequests != 2 {
		t.Errorf("Expected SuccessfulRequests to be 2, got %d", report.SuccessfulRequests)
	}

	if report.StatusDistribution[200] != 2 {
		t.Errorf("Expected StatusDistribution[200] to be 2, got %d", report.StatusDistribution[200])
	}

	if report.StatusDistribution[404] != 1 {
		t.Errorf("Expected StatusDistribution[404] to be 1, got %d", report.StatusDistribution[404])
	}

	if report.StatusDistribution[500] != 1 {
		t.Errorf("Expected StatusDistribution[500] to be 1, got %d", report.StatusDistribution[500])
	}

	if len(report.Errors) != 1 {
		t.Errorf("Expected 1 error, got %d", len(report.Errors))
	}
}
