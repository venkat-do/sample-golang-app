package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"time"
)

type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp string            `json:"timestamp"`
	Service   string            `json:"service"`
	Version   string            `json:"version"`
	Runtime   map[string]string `json:"runtime"`
}

type InfoResponse struct {
	Message     string            `json:"message"`
	Service     string            `json:"service"`
	Environment string            `json:"environment"`
	Runtime     map[string]string `json:"runtime"`
	Timestamp   string            `json:"timestamp"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Service:   "sample-golang-app",
		Version:   "1.0.0",
		Runtime: map[string]string{
			"language": "Go",
			"version":  runtime.Version(),
			"arch":     runtime.GOARCH,
			"os":       runtime.GOOS,
		},
	}

	json.NewEncoder(w).Encode(response)
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	env := os.Getenv("GO_ENV")
	if env == "" {
		env = "development"
	}

	response := InfoResponse{
		Message:     "Hello from Sample Golang App! 🚀",
		Service:     "sample-golang-app",
		Environment: env,
		Runtime: map[string]string{
			"language":   "Go",
			"version":    runtime.Version(),
			"goroutines": fmt.Sprintf("%d", runtime.NumGoroutine()),
			"arch":       runtime.GOARCH,
			"os":         runtime.GOOS,
		},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	json.NewEncoder(w).Encode(response)
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	metrics := map[string]interface{}{
		"memory": map[string]interface{}{
			"allocated_mb":       m.Alloc / 1024 / 1024,
			"total_allocated_mb": m.TotalAlloc / 1024 / 1024,
			"sys_mb":             m.Sys / 1024 / 1024,
			"gc_runs":            m.NumGC,
		},
		"runtime": map[string]interface{}{
			"goroutines": runtime.NumGoroutine(),
			"cpu_count":  runtime.NumCPU(),
			"go_version": runtime.Version(),
		},
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}

	json.NewEncoder(w).Encode(metrics)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/metrics", metricsHandler)

	fmt.Printf("🚀 Sample Golang App starting on port %s\n", port)
	fmt.Printf("📊 Health check: http://localhost:%s/health\n", port)
	fmt.Printf("📈 Metrics: http://localhost:%s/metrics\n", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}
