package stresstest

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewStressTester(t *testing.T) {
	tester := NewStressTester()

	if tester.client == nil {
		t.Error("Expected client to be initialized")
	}

	if tester.client.Timeout != 30*time.Second {
		t.Errorf("Expected timeout to be 30s, got %v", tester.client.Timeout)
	}
}

func TestExecute_SingleRequest(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))
	defer server.Close()

	tester := NewStressTester()
	config := Config{
		URL:         server.URL,
		Requests:    1,
		Concurrency: 1,
	}

	report := tester.Execute(config)

	if report.TotalRequests != 1 {
		t.Errorf("Expected TotalRequests to be 1, got %d", report.TotalRequests)
	}

	if report.SuccessfulRequests != 1 {
		t.Errorf("Expected SuccessfulRequests to be 1, got %d", report.SuccessfulRequests)
	}

	if report.StatusDistribution[200] != 1 {
		t.Errorf("Expected StatusDistribution[200] to be 1, got %d", report.StatusDistribution[200])
	}

	if len(report.Errors) != 0 {
		t.Errorf("Expected no errors, got %d", len(report.Errors))
	}

	if report.TotalTime <= 0 {
		t.Error("Expected TotalTime to be greater than 0")
	}
}

func TestExecute_MultipleRequests(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))
	defer server.Close()

	tester := NewStressTester()
	config := Config{
		URL:         server.URL,
		Requests:    5,
		Concurrency: 2,
	}

	report := tester.Execute(config)

	if report.TotalRequests != 5 {
		t.Errorf("Expected TotalRequests to be 5, got %d", report.TotalRequests)
	}

	if report.SuccessfulRequests != 5 {
		t.Errorf("Expected SuccessfulRequests to be 5, got %d", report.SuccessfulRequests)
	}

	if report.StatusDistribution[200] != 5 {
		t.Errorf("Expected StatusDistribution[200] to be 5, got %d", report.StatusDistribution[200])
	}
}

func TestExecute_ServerError(t *testing.T) {
	// Create test server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error"))
	}))
	defer server.Close()

	tester := NewStressTester()
	config := Config{
		URL:         server.URL,
		Requests:    3,
		Concurrency: 1,
	}

	report := tester.Execute(config)

	if report.TotalRequests != 3 {
		t.Errorf("Expected TotalRequests to be 3, got %d", report.TotalRequests)
	}

	if report.SuccessfulRequests != 0 {
		t.Errorf("Expected SuccessfulRequests to be 0, got %d", report.SuccessfulRequests)
	}

	if report.StatusDistribution[500] != 3 {
		t.Errorf("Expected StatusDistribution[500] to be 3, got %d", report.StatusDistribution[500])
	}
}

func TestExecute_InvalidURL(t *testing.T) {
	tester := NewStressTester()
	config := Config{
		URL:         "http://localhost:99999/invalid", // Invalid port
		Requests:    2,
		Concurrency: 1,
	}

	report := tester.Execute(config)

	if report.TotalRequests != 2 {
		t.Errorf("Expected TotalRequests to be 2, got %d", report.TotalRequests)
	}

	// An invalid URL should result in errors
	if len(report.Errors) == 0 {
		t.Errorf("Expected errors for invalid URL, got %d errors", len(report.Errors))
	}

	if report.SuccessfulRequests > 0 {
		t.Errorf("Expected no successful requests for invalid URL, got %d", report.SuccessfulRequests)
	}
}

func TestExecute_ConcurrencyGreaterThanRequests(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))
	defer server.Close()

	tester := NewStressTester()
	config := Config{
		URL:         server.URL,
		Requests:    3,
		Concurrency: 10, // Greater than requests
	}

	report := tester.Execute(config)

	if report.TotalRequests != 3 {
		t.Errorf("Expected TotalRequests to be 3, got %d", report.TotalRequests)
	}

	if report.SuccessfulRequests != 3 {
		t.Errorf("Expected SuccessfulRequests to be 3, got %d", report.SuccessfulRequests)
	}
}

func TestExecute_MixedStatusCodes(t *testing.T) {
	requestCount := 0
	// Create test server that returns different codes
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		switch requestCount {
		case 1:
			w.WriteHeader(http.StatusOK)
		case 2:
			w.WriteHeader(http.StatusNotFound)
		case 3:
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusOK)
		}
		w.Write([]byte("Response"))
	}))
	defer server.Close()

	tester := NewStressTester()
	config := Config{
		URL:         server.URL,
		Requests:    5,
		Concurrency: 2,
	}

	report := tester.Execute(config)

	if report.TotalRequests != 5 {
		t.Errorf("Expected TotalRequests to be 5, got %d", report.TotalRequests)
	}

	// Check if we have different status codes
	if report.StatusDistribution[200] == 0 {
		t.Error("Expected some 200 status codes")
	}

	if report.StatusDistribution[404] == 0 {
		t.Error("Expected some 404 status codes")
	}

	if report.StatusDistribution[500] == 0 {
		t.Error("Expected some 500 status codes")
	}
}
