package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/atlasgrid/internal/telemetry"

	"github.com/atlasgrid/internal/worker"
)

func main() {
	var (
		nodeID        = flag.String("id", "worker-1", "Node ID")
		hostname      = flag.String("hostname", "localhost", "Hostname")
		cpu           = flag.Int("cpu", 4, "CPU Cores available")
		ram           = flag.Int("ram", 4096, "RAM MB available")
		schedulerAddr = flag.String("scheduler", "localhost:50051", "Scheduler gRPC address")
	)
	flag.Parse()

	// 0. Initialize OpenTelemetry
	tp, err := telemetry.InitTracer(*nodeID, "jaeger:4317")
	if err == nil {
		defer tp.Shutdown(context.Background())
	}

	w, err := worker.NewWorkerNode(*nodeID, *hostname, *cpu, *ram, *schedulerAddr)
	if err != nil {
		log.Fatalf("Failed to initialize worker: %v", err)
	}

	go w.Start()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down worker...")
}
