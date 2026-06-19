package scheduler

import (
	"github.com/atlasgrid/pkg/models"
)

// SchedulingPolicy defines the interface for task assignment algorithms
type SchedulingPolicy interface {
	// SelectWorker returns the best worker for a given task, or nil if none fits
	SelectWorker(task *models.Task, workers []*models.Worker) *models.Worker
	Name() string
}

// RoundRobinScheduler assigns tasks evenly across all available workers
type RoundRobinScheduler struct {
	lastIndex int
}

func (s *RoundRobinScheduler) SelectWorker(task *models.Task, workers []*models.Worker) *models.Worker {
	if len(workers) == 0 {
		return nil
	}
	s.lastIndex = (s.lastIndex + 1) % len(workers)
	return workers[s.lastIndex]
}

func (s *RoundRobinScheduler) Name() string { return "RoundRobin" }

// LeastLoadedScheduler assigns tasks to the worker with the lowest active CPU load
type LeastLoadedScheduler struct{}

func (s *LeastLoadedScheduler) SelectWorker(task *models.Task, workers []*models.Worker) *models.Worker {
	var best *models.Worker
	minLoad := 999999.0

	for _, w := range workers {
		// A simple heuristic: we assume we track ActiveTasks somewhere, or we can use CPUAvail
		// Since CPUAvail goes down as tasks are assigned, we want the worker with the MOST CPUAvail
		load := float64(w.CPUAvail) * -1.0 // Invert to find minimum
		if best == nil || load < minLoad {
			best = w
			minLoad = load
		}
	}
	return best
}

func (s *LeastLoadedScheduler) Name() string { return "LeastLoaded" }

// ResourceAwareScheduler ensures workers have exact CPU/RAM capacity for the task
type ResourceAwareScheduler struct{}

func (s *ResourceAwareScheduler) SelectWorker(task *models.Task, workers []*models.Worker) *models.Worker {
	var best *models.Worker
	// Find the worker that has enough capacity, and has the *least* excess capacity (bin packing)
	minExcess := 999999
	
	for _, w := range workers {
		if w.CPUAvail >= task.CPUReq && w.RAMAvail >= task.RAMReq {
			excess := (w.CPUAvail - task.CPUReq) + (w.RAMAvail - task.RAMReq)
			if best == nil || excess < minExcess {
				best = w
				minExcess = excess
			}
		}
	}
	return best
}

func (s *ResourceAwareScheduler) Name() string { return "ResourceAware" }
