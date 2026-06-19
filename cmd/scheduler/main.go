package main

import (
	"context"
	"flag"
	"log"
	"net"
	"time"

	"github.com/atlasgrid/internal/telemetry"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"

	"github.com/atlasgrid/internal/api"
	"github.com/atlasgrid/internal/recovery"
	"github.com/atlasgrid/internal/registry"
	"github.com/atlasgrid/internal/scheduler"
	"github.com/atlasgrid/internal/storage"
	"github.com/atlasgrid/pkg/protocol"
	"google.golang.org/grpc"
)

func main() {
	var (
		nodeID   = flag.String("id", "scheduler-1", "Node ID")
		grpcAddr = flag.String("grpc", ":50051", "gRPC bind address")
		raftAddr = flag.String("raft", ":5000", "Raft bind address")
		raftDir  = flag.String("raft-dir", "./raft-data", "Raft storage directory")
		dbDSN    = flag.String("db", "host=localhost user=postgres password=postgres dbname=atlasgrid port=5432 sslmode=disable", "Postgres DSN")
	)
	flag.Parse()

	// 0. Initialize OpenTelemetry
	tp, err := telemetry.InitTracer(*nodeID, "jaeger:4317")
	if err == nil {
		defer tp.Shutdown(context.Background())
	}

	// 1. Setup DB
	store, err := storage.NewStore(*dbDSN)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 2. Setup Registry
	reg := registry.NewRegistry(store.DB, 15*time.Second)

	// 3. Setup Raft
	raftNode, err := scheduler.SetupRaft(*nodeID, *raftAddr, *raftDir, reg)
	if err != nil {
		log.Fatalf("Failed to initialize Raft: %v", err)
	}

	// 4. Setup Lease Sweeper 
	// In production, only the leader should sweep to avoid DB contention,
	// but sweeping is idempotent so multiple nodes doing it safely is fine.
	sweeper := recovery.NewLeaseSweeper(store.DB, 10*time.Second)
	sweeper.Start()

	// 5. Start HTTP API Server
	apiServer := api.NewServer(store.DB, raftNode, reg)
	go func() {
		log.Printf("Starting HTTP API on :8080")
		if err := apiServer.Start(":8080"); err != nil {
			log.Fatalf("API Server failed: %v", err)
		}
	}()

	// 6. Start gRPC Server
	lis, err := net.Listen("tcp", *grpcAddr)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	srv := scheduler.NewGRPCServer(store.DB, raftNode, reg)
	protocol.RegisterSchedulerServiceServer(grpcServer, srv)

	log.Printf("Scheduler %s started on %s", *nodeID, *grpcAddr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
