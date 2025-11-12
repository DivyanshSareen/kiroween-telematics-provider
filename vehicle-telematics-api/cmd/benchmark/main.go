package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type GPSPing struct {
	VehicleID int64     `json:"vehicle_id"`
	DriverID  int64     `json:"driver_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Timestamp time.Time `json:"timestamp"`
}

type BenchmarkResult struct {
	TotalRequests   int
	SuccessCount    int
	FailureCount    int
	TotalDuration   time.Duration
	AvgResponseTime time.Duration
	MinResponseTime time.Duration
	MaxResponseTime time.Duration
	RequestsPerSec  float64
}

var (
	baseURL     = flag.String("url", "http://localhost:8080", "API base URL")
	numRequests = flag.Int("requests", 100, "Number of requests to send")
	concurrent  = flag.Int("concurrent", 10, "Number of concurrent workers")
	batchSize   = flag.Int("batch", 1, "Batch size (1 for single requests)")
	useBatch    = flag.Bool("use-batch", false, "Use batch endpoint")
)

// Test data
var vehicles = []int64{12345, 12346, 12347}
var drivers = []int64{67890, 67891, 67892}

func main() {
	flag.Parse()

	fmt.Println("========================================")
	fmt.Println("Vehicle Telematics API Benchmark")
	fmt.Println("========================================")
	fmt.Printf("URL: %s\n", *baseURL)
	fmt.Printf("Total Requests: %d\n", *numRequests)
	fmt.Printf("Concurrent Workers: %d\n", *concurrent)
	fmt.Printf("Batch Size: %d\n", *batchSize)
	fmt.Printf("Use Batch Endpoint: %v\n", *useBatch)
	fmt.Println("========================================\n")

	// Run benchmark
	result := runBenchmark()

	// Print results
	fmt.Println("\n========================================")
	fmt.Println("Benchmark Results")
	fmt.Println("========================================")
	fmt.Printf("Total Requests:      %d\n", result.TotalRequests)
	fmt.Printf("Successful:          %d\n", result.SuccessCount)
	fmt.Printf("Failed:              %d\n", result.FailureCount)
	fmt.Printf("Total Duration:      %v\n", result.TotalDuration)
	fmt.Printf("Avg Response Time:   %v\n", result.AvgResponseTime)
	fmt.Printf("Min Response Time:   %v\n", result.MinResponseTime)
	fmt.Printf("Max Response Time:   %v\n", result.MaxResponseTime)
	fmt.Printf("Requests/sec:        %.2f\n", result.RequestsPerSec)
	fmt.Println("========================================")
}

func runBenchmark() BenchmarkResult {
	var wg sync.WaitGroup
	var mu sync.Mutex

	successCount := 0
	failureCount := 0
	responseTimes := make([]time.Duration, 0, *numRequests)

	startTime := time.Now()

	// Create worker pool
	requestChan := make(chan int, *numRequests)

	// Start workers
	for i := 0; i < *concurrent; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for range requestChan {
				duration, err := sendRequest()

				mu.Lock()
				if err != nil {
					failureCount++
				} else {
					successCount++
					responseTimes = append(responseTimes, duration)
				}
				mu.Unlock()
			}
		}(i)
	}

	// Send requests
	for i := 0; i < *numRequests; i++ {
		requestChan <- i
	}
	close(requestChan)

	// Wait for all workers to finish
	wg.Wait()

	totalDuration := time.Since(startTime)

	// Calculate statistics
	var avgResponseTime, minResponseTime, maxResponseTime time.Duration
	if len(responseTimes) > 0 {
		var sum time.Duration
		minResponseTime = responseTimes[0]
		maxResponseTime = responseTimes[0]

		for _, rt := range responseTimes {
			sum += rt
			if rt < minResponseTime {
				minResponseTime = rt
			}
			if rt > maxResponseTime {
				maxResponseTime = rt
			}
		}
		avgResponseTime = sum / time.Duration(len(responseTimes))
	}

	requestsPerSec := float64(successCount) / totalDuration.Seconds()

	return BenchmarkResult{
		TotalRequests:   *numRequests,
		SuccessCount:    successCount,
		FailureCount:    failureCount,
		TotalDuration:   totalDuration,
		AvgResponseTime: avgResponseTime,
		MinResponseTime: minResponseTime,
		MaxResponseTime: maxResponseTime,
		RequestsPerSec:  requestsPerSec,
	}
}

func sendRequest() (time.Duration, error) {
	var payload interface{}

	if *useBatch {
		// Create batch of GPS pings
		batch := make([]GPSPing, *batchSize)
		for i := 0; i < *batchSize; i++ {
			batch[i] = generateRandomGPSPing()
		}
		payload = batch
	} else {
		// Single GPS ping
		payload = generateRandomGPSPing()
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}

	url := fmt.Sprintf("%s/api/gps", *baseURL)

	startTime := time.Now()
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	duration := time.Since(startTime)

	if err != nil {
		fmt.Printf("HTTP error: %v\n", err)
		return duration, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		// Read response body for error details
		var body bytes.Buffer
		body.ReadFrom(resp.Body)
		fmt.Printf("Status %d: %s\n", resp.StatusCode, body.String())
		return duration, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return duration, nil
}

func generateRandomGPSPing() GPSPing {
	// Random vehicle and driver from test data
	vehicle := vehicles[rand.Intn(len(vehicles))]
	driver := drivers[rand.Intn(len(drivers))]

	// Random coordinates (San Francisco area)
	lat := 37.7 + rand.Float64()*0.2   // 37.7 to 37.9
	lon := -122.5 + rand.Float64()*0.2 // -122.5 to -122.3

	return GPSPing{
		VehicleID: vehicle,
		DriverID:  driver,
		Latitude:  lat,
		Longitude: lon,
		Timestamp: time.Now().UTC(),
	}
}
