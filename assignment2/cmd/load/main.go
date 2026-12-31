package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

const (
	baseURL            = "http://localhost:8080"
	numGoroutines      = 50
	requestsPerRoutine = 20
)

type statsResponse struct {
	Requests      int64 `json:"requests"`
	Keys          int   `json:"keys"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}

func main() {
	client := &http.Client{Timeout: 5 * time.Second}
	var wg sync.WaitGroup
	var sent atomic.Int64

	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(workerID int) {
			defer wg.Done()
			for j := 0; j < requestsPerRoutine; j++ {
				payload, _ := json.Marshal(map[string]string{
					"key":   fmt.Sprintf("k-%d-%d", workerID, j),
					"value": fmt.Sprintf("v-%d-%d", workerID, j),
				})
				resp, err := client.Post(baseURL+"/data", "application/json", bytes.NewReader(payload))
				if err != nil {
					fmt.Printf("request error: %v\n", err)
					continue
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				sent.Add(1)
			}
		}(i)
	}

	wg.Wait()

	resp, err := client.Get(baseURL + "/stats")
	if err != nil {
		fmt.Printf("failed to fetch /stats: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var stats statsResponse
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		fmt.Printf("failed to decode /stats: %v\n", err)
		return
	}

	fmt.Printf("Requests sent: %d\n", sent.Load())
	fmt.Printf("/stats reports: requests=%d keys=%d uptime_seconds=%d\n",
		stats.Requests, stats.Keys, stats.UptimeSeconds)
}
