package worker

import (
	"log"
	"time"

	"github.com/atlasgrid/pkg/protocol"
)

// ExecuteTask simulates processing of AI workloads based on the task type
func ExecuteTask(task *protocol.TaskAssignment) (string, error) {
	log.Printf("Starting task %s (Type: %s, CPU: %d, RAM: %dMB)", 
		task.TaskId, task.TaskType, task.CpuReq, task.RamReq)
		
	// Simulate work duration based on task type
	switch task.TaskType {
	case "embedding-generation":
		time.Sleep(2 * time.Second)
		return "Generated 1536-dimensional embedding vector", nil
	case "image-inference":
		time.Sleep(5 * time.Second)
		return "Detected objects: [car, pedestrian, traffic_light]", nil
	case "pdf-processing":
		time.Sleep(3 * time.Second)
		return "Extracted 42 pages of text content", nil
	default:
		// Generic fallback task
		time.Sleep(1 * time.Second)
		return "Completed generic task execution", nil
	}
}
