package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"

	"stress-test/internal/stresstest"
	"stress-test/pkg/report"
)

var (
	url         string
	requests    int
	concurrency int
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "stress-test",
	Short: "Load testing tool for web services",
	Long: `A CLI tool for performing load tests on web services.
Allows specifying URL, number of requests and concurrency level.

Usage example:
  stress-test --url=https://www.google.com --requests=1000 --concurrency=10`,
	Run: runStressTest,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Persistent flags
	rootCmd.PersistentFlags().StringVar(&url, "url", "", "URL of the service to be tested (required)")
	rootCmd.PersistentFlags().IntVar(&requests, "requests", 100, "Total number of requests")
	rootCmd.PersistentFlags().IntVar(&concurrency, "concurrency", 10, "Number of concurrent calls")

	// Mark URL as required
	rootCmd.MarkPersistentFlagRequired("url")
}

// runStressTest executes the load test
func runStressTest(cmd *cobra.Command, args []string) {
	validateInputs()

	fmt.Printf("Starting load test:\n")
	fmt.Printf("URL: %s\n", url)
	fmt.Printf("Total requests: %d\n", requests)
	fmt.Printf("Concurrency: %d\n", concurrency)
	fmt.Println("----------------------------------------")

	tester := stresstest.NewStressTester()
	config := stresstest.Config{
		URL:         url,
		Requests:    requests,
		Concurrency: concurrency,
	}

	report := tester.Execute(config)
	printReport(report)
}

// validateInputs validates input parameters
func validateInputs() {
	if url == "" {
		log.Fatal("URL is required. Use --url to specify the service URL.")
	}

	if requests <= 0 {
		log.Fatal("Number of requests must be greater than zero.")
	}

	if concurrency <= 0 {
		log.Fatal("Concurrency level must be greater than zero.")
	}
}

// printReport displays the test report
func printReport(report *report.Report) {
	fmt.Println("\n========================================")
	fmt.Println("LOAD TEST REPORT")
	fmt.Println("========================================")
	fmt.Printf("Total execution time: %v\n", report.TotalTime)
	fmt.Printf("Total requests made: %d\n", report.TotalRequests)
	fmt.Printf("Requests with status 200: %d\n", report.SuccessfulRequests)
	fmt.Printf("Success rate: %.2f%%\n", report.GetSuccessRate())

	if len(report.Errors) > 0 {
		fmt.Printf("Errors found: %d\n", len(report.Errors))
	}

	if len(report.StatusDistribution) > 0 {
		fmt.Println("\nStatus code distribution:")
		for status, count := range report.StatusDistribution {
			fmt.Printf("  %d: %d requests\n", status, count)
		}
	}

	fmt.Println("========================================")
}
