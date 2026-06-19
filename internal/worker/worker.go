package worker

import (
	"context"
	"log"
	"time"

	"go.opentelemetry.io/otel"

	"github.com/atlasgrid/pkg/protocol"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type WorkerNode struct {
	ID        string
	Hostname  string
	CPUAvail  int
	RAMAvail  int
	Scheduler string
	Client    protocol.SchedulerServiceClient
	Conn      *grpc.ClientConn
}

func NewWorkerNode(id, hostname string, cpu, ram int, schedulerAddr string) (*WorkerNode, error) {
	conn, err := grpc.Dial(schedulerAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		return nil, err
	}

	client := protocol.NewSchedulerServiceClient(conn)

	return &WorkerNode{
		ID:        id,
		Hostname:  hostname,
		CPUAvail:  cpu,
		RAMAvail:  ram,
		Scheduler: schedulerAddr,
		Client:    client,
		Conn:      conn,
	}, nil
}

func (w *WorkerNode) Start() {
	defer w.Conn.Close()

	// 1. Register with Scheduler
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := w.Client.RegisterWorker(ctx, &protocol.RegisterRequest{
		WorkerId: w.ID,
		Hostname: w.Hostname,
		CpuAvail: int32(w.CPUAvail),
		RamAvail: int32(w.RAMAvail),
	})
	
	if err != nil {
		log.Fatalf("Failed to register worker: %v", err)
	}

	// Handle Leader Redirect
	if !resp.Success && resp.LeaderId != "" {
		log.Printf("Scheduler is not leader. Redirecting to %s", resp.LeaderId)
		w.Scheduler = resp.LeaderId
		// Reconnect to leader
		w.Conn.Close()
		w.Conn, _ = grpc.Dial(w.Scheduler,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		)
		w.Client = protocol.NewSchedulerServiceClient(w.Conn)
		
		// Retry registration with leader
		w.Client.RegisterWorker(context.Background(), &protocol.RegisterRequest{
			WorkerId: w.ID,
			Hostname: w.Hostname,
			CpuAvail: int32(w.CPUAvail),
			RamAvail: int32(w.RAMAvail),
		})
	}

	log.Printf("Successfully registered worker %s with scheduler", w.ID)

	// 2. Start heartbeat loop
	go w.heartbeatLoop()

	// 3. Start pull loop
	w.pullLoop()
}

func (w *WorkerNode) heartbeatLoop() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, err := w.Client.Heartbeat(ctx, &protocol.HeartbeatRequest{
			WorkerId: w.ID,
		})
		cancel()

		if err != nil {
			log.Printf("Heartbeat failed: %v", err)
		}
	}
}

func (w *WorkerNode) pullLoop() {
	// Simple polling interval
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		
		tracer := otel.Tracer("atlasgrid/worker")
		ctxTrace, span := tracer.Start(context.Background(), "Worker.ProcessTaskCycle")

		ctx, cancel := context.WithTimeout(ctxTrace, 5*time.Second)
		
		taskResp, err := w.Client.RequestTask(ctx, &protocol.TaskRequest{
			WorkerId:     w.ID,
			CpuAvailable: int32(w.CPUAvail),
			RamAvailable: int32(w.RAMAvail),
		})
		cancel()

		if err != nil {
			log.Printf("Failed to request task: %v", err)
			span.End()
			continue
		}

		if taskResp.HasTask {
			log.Printf("Received task %s from scheduler", taskResp.TaskId)
			
			// Execute task
			_, execSpan := tracer.Start(ctxTrace, "ExecuteTask")
			result, err := ExecuteTask(taskResp)
			execSpan.End()
			
			// Report result
			reportCtx, reportCancel := context.WithTimeout(ctxTrace, 5*time.Second)
			
			if err != nil {
				w.Client.ReportTaskResult(reportCtx, &protocol.TaskResultRequest{
					WorkerId:     w.ID,
					TaskId:       taskResp.TaskId,
					Success:      false,
					ErrorMessage: err.Error(),
				})
			} else {
				w.Client.ReportTaskResult(reportCtx, &protocol.TaskResultRequest{
					WorkerId:   w.ID,
					TaskId:     taskResp.TaskId,
					Success:    true,
					ResultData: result,
				})
			}
			reportCancel()
		}
		span.End()
	}
}
