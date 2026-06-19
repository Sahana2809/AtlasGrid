package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	QueueDepth = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "atlas_queue_depth",
		Help: "Current number of pending tasks in the queue",
	}, []string{"task_type"})

	SchedulerLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "atlas_scheduler_latency_seconds",
		Help: "Latency of scheduler gRPC endpoints",
	}, []string{"endpoint"})

	TaskExecutionTime = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "atlas_task_execution_time_seconds",
		Help: "Time taken to execute a task by workers",
	}, []string{"task_type", "worker_id"})

	LeaseExpirations = promauto.NewCounter(prometheus.CounterOpts{
		Name: "atlas_lease_expirations_total",
		Help: "Total number of expired task leases swept",
	})

	LeaderElections = promauto.NewCounter(prometheus.CounterOpts{
		Name: "atlas_leader_elections_total",
		Help: "Total number of raft leader elections",
	})
)
