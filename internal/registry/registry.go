package registry

import (
	"log"
	"sync"
	"time"

	"github.com/atlasgrid/pkg/models"
	"gorm.io/gorm"
)

// Registry manages worker nodes and their heartbeat status
type Registry struct {
	mu      sync.RWMutex
	workers map[string]*models.Worker
	db      *gorm.DB
	timeout time.Duration
}

// NewRegistry initializes the worker registry and starts the monitoring goroutine
func NewRegistry(db *gorm.DB, timeout time.Duration) *Registry {
	r := &Registry{
		workers: make(map[string]*models.Worker),
		db:      db,
		timeout: timeout,
	}

	go r.monitor()
	return r
}

// Register adds or updates a worker in the registry
func (r *Registry) Register(id, hostname string, cpuAvail, ramAvail int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	w := &models.Worker{
		ID:            id,
		Hostname:      hostname,
		CPUAvail:      cpuAvail,
		RAMAvail:      ramAvail,
		State:         "ACTIVE",
		LastHeartbeat: time.Now(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	r.workers[id] = w

	// Upsert into the database
	r.db.Save(w)
	log.Printf("Worker %s registered in DB (CPU: %d, RAM: %dMB)", id, cpuAvail, ramAvail)
}

// RegisterMemory adds or updates a worker in memory only (used by Raft FSM)
func (r *Registry) RegisterMemory(id, hostname string, cpuAvail, ramAvail int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	w := &models.Worker{
		ID:            id,
		Hostname:      hostname,
		CPUAvail:      cpuAvail,
		RAMAvail:      ramAvail,
		State:         "ACTIVE",
		LastHeartbeat: time.Now(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	r.workers[id] = w
}

// Heartbeat updates the worker's last heartbeat timestamp
func (r *Registry) Heartbeat(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	w, exists := r.workers[id]
	if !exists {
		return false
	}

	w.LastHeartbeat = time.Now()
	w.UpdatedAt = time.Now()
	
	// Fast update for just the heartbeat timestamp
	r.db.Model(w).Updates(map[string]interface{}{
		"last_heartbeat": w.LastHeartbeat,
		"updated_at":     w.UpdatedAt,
	})
	
	return true
}

// HeartbeatMemory updates the worker's last heartbeat timestamp in memory only (used by Raft FSM)
func (r *Registry) HeartbeatMemory(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	w, exists := r.workers[id]
	if !exists {
		return false
	}

	w.LastHeartbeat = time.Now()
	w.UpdatedAt = time.Now()
	
	return true
}

func (r *Registry) monitor() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		r.checkDeadWorkers()
	}
}

func (r *Registry) checkDeadWorkers() {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	for id, w := range r.workers {
		if now.Sub(w.LastHeartbeat) > r.timeout {
			log.Printf("Worker %s missed heartbeat. Marking as DEAD.", id)
			
			// Update worker state in DB
			w.State = "DEAD"
			w.UpdatedAt = now
			r.db.Save(w)

			// Fast failover: Re-queue tasks assigned to this dead worker
			r.db.Model(&models.Task{}).
				Where("worker_id = ? AND state IN ?", id, []string{"ASSIGNED", "RUNNING"}).
				Updates(map[string]interface{}{
					"state":     "PENDING",
					"worker_id": "",
				})

			// Remove from active map
			delete(r.workers, id)
		}
	}
}

// GetWorkers returns a snapshot of currently registered active workers
func (r *Registry) GetWorkers() map[string]*models.Worker {
	r.mu.RLock()
	defer r.mu.RUnlock()

	workersCopy := make(map[string]*models.Worker)
	for id, w := range r.workers {
		workersCopy[id] = w
	}
	return workersCopy
}
