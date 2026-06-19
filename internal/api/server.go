package api

import (
	"encoding/json"
	"net/http"

	"github.com/atlasgrid/internal/registry"
	"github.com/atlasgrid/internal/scheduler"
	"github.com/atlasgrid/pkg/models"
	"gorm.io/gorm"
)

type Server struct {
	db       *gorm.DB
	raftNode *scheduler.RaftNode
	registry *registry.Registry
}

func NewServer(db *gorm.DB, raftNode *scheduler.RaftNode, reg *registry.Registry) *Server {
	return &Server{
		db:       db,
		raftNode: raftNode,
		registry: reg,
	}
}

func (s *Server) Start(addr string) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/cluster", s.handleCluster)
	mux.HandleFunc("/api/tasks", s.handleTasks)

	// Add CORS middleware to support local Vite dev server
	handler := corsMiddleware(mux)

	return http.ListenAndServe(addr, handler)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleCluster(w http.ResponseWriter, r *http.Request) {
	workers := s.registry.GetWorkers()
	
	response := map[string]interface{}{
		"leader":   s.raftNode.GetLeaderAddress(),
		"isLeader": s.raftNode.IsLeader(),
		"workers":  workers,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	var taskCounts []struct {
		State string
		Count int
	}

	s.db.Model(&models.Task{}).Select("state, count(*) as count").Group("state").Scan(&taskCounts)

	var recentTasks []models.Task
	s.db.Order("updated_at desc").Limit(20).Find(&recentTasks)

	response := map[string]interface{}{
		"counts": taskCounts,
		"recent": recentTasks,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
