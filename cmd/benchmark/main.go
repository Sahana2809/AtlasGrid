package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"sort"
	"time"

	"github.com/atlasgrid/internal/queue"
	"github.com/atlasgrid/internal/storage"
	"github.com/atlasgrid/pkg/models"
	"github.com/google/uuid"
)

func main() {
	var (
		jobs     = flag.Int("jobs", 1000, "Number of jobs to simulate")
		scenario = flag.String("scenario", "baseline", "Benchmark scenario")
		dbDSN    = flag.String("db", "host=localhost user=postgres password=postgres dbname=atlasgrid port=5432 sslmode=disable", "Postgres DSN")
	)
	flag.Parse()

	fmt.Printf("Starting AtlasGrid Benchmark Suite...\n")
	fmt.Printf("Scenario: %s\n", *scenario)
	fmt.Printf("Target Jobs: %d\n", *jobs)

	store, err := storage.NewStore(*dbDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	taskTypes := []models.TaskType{
		models.EmbeddingGeneration,
		models.ImageInference,
		models.PDFProcessing,
	}

	start := time.Now()
	jobID := uuid.New().String()

	// Seed database with tasks
	for i := 0; i < *jobs; i++ {
		task := &models.Task{
			ID:       uuid.New().String(),
			JobID:    jobID,
			Type:     taskTypes[rand.Intn(len(taskTypes))],
			CPUReq:   1,
			RAMReq:   512,
			Priority: rand.Intn(10),
		}
		if err := queue.EnqueueTask(store.DB, task); err != nil {
			log.Fatalf("Failed to enqueue task: %v", err)
		}
		if i > 0 && i%100 == 0 {
			fmt.Printf("Enqueued %d tasks...\n", i)
		}
	}
	enqueueDuration := time.Since(start)

	fmt.Printf("Finished enqueuing %d tasks in %v. Waiting for cluster execution...\n", *jobs, enqueueDuration)

	// Wait for execution
	var latencies []float64
	for {
		var completedTasks []models.Task
		err := store.DB.Where("job_id = ? AND (state = ? OR state = ?)", jobID, "COMPLETED", "FAILED").Find(&completedTasks).Error
		if err != nil {
			log.Fatalf("Failed to poll db: %v", err)
		}

		if len(completedTasks) == *jobs {
			for _, t := range completedTasks {
				// Calculate execution latency
				lat := t.UpdatedAt.Sub(t.CreatedAt).Seconds()
				latencies = append(latencies, lat)
			}
			break
		}

		fmt.Printf("Completed %d / %d\n", len(completedTasks), *jobs)
		time.Sleep(1 * time.Second)
	}

	totalDuration := time.Since(start)
	sort.Float64s(latencies)

	p50 := latencies[int(float64(len(latencies))*0.50)]
	p95 := latencies[int(float64(len(latencies))*0.95)]
	p99 := latencies[int(float64(len(latencies))*0.99)]
	throughput := float64(*jobs) / totalDuration.Seconds()

	fmt.Printf("\n--- Benchmark Report ---\n")
	fmt.Printf("Scenario: %s\n", *scenario)
	fmt.Printf("Tasks completed: %d\n", *jobs)
	fmt.Printf("Total Duration: %v\n", totalDuration)
	fmt.Printf("Execution Throughput: %.2f tasks/sec\n", throughput)
	fmt.Printf("P50 Latency: %.2fs\n", p50)
	fmt.Printf("P95 Latency: %.2fs\n", p95)
	fmt.Printf("P99 Latency: %.2fs\n", p99)

	report := map[string]interface{}{
		"scenario":   *scenario,
		"tasks":      *jobs,
		"duration":   totalDuration.Seconds(),
		"throughput": throughput,
		"p50":        p50,
		"p95":        p95,
		"p99":        p99,
	}

	b, _ := json.MarshalIndent(report, "", "  ")
	os.WriteFile("benchmark.json", b, 0644)
	fmt.Printf("\nSaved report to benchmark.json\n")
}
