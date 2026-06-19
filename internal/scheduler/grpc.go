package scheduler

import (
	"context"
	"encoding/json"
	"time"

	"github.com/atlasgrid/internal/queue"
	"github.com/atlasgrid/internal/registry"
	"github.com/atlasgrid/pkg/protocol"
	"gorm.io/gorm"
)

type GRPCServer struct {
	protocol.UnimplementedSchedulerServiceServer
	db       *gorm.DB
	raftNode *RaftNode
	registry *registry.Registry
}

func NewGRPCServer(db *gorm.DB, raftNode *RaftNode, reg *registry.Registry) *GRPCServer {
	return &GRPCServer{
		db:       db,
		raftNode: raftNode,
		registry: reg,
	}
}

func (s *GRPCServer) RegisterWorker(ctx context.Context, req *protocol.RegisterRequest) (*protocol.RegisterResponse, error) {
	if !s.raftNode.IsLeader() {
		return &protocol.RegisterResponse{
			Success:  false,
			LeaderId: s.raftNode.GetLeaderAddress(),
			Message:  "Not the leader",
		}, nil
	}

	// 1. Replicate State to Followers via Raft FSM
	cmd := FSMCommand{
		Action:   "RegisterWorker",
		ID:       req.WorkerId,
		Hostname: req.Hostname,
		CPU:      int(req.CpuAvail),
		RAM:      int(req.RamAvail),
	}
	b, _ := json.Marshal(cmd)
	if err := s.raftNode.Raft.Apply(b, time.Second).Error(); err != nil {
		return nil, err
	}

	// 2. Leader updates PostgreSQL
	s.registry.Register(req.WorkerId, req.Hostname, int(req.CpuAvail), int(req.RamAvail))
	return &protocol.RegisterResponse{
		Success: true,
	}, nil
}

func (s *GRPCServer) Heartbeat(ctx context.Context, req *protocol.HeartbeatRequest) (*protocol.HeartbeatResponse, error) {
	if !s.raftNode.IsLeader() {
		return &protocol.HeartbeatResponse{
			Acknowledged: false,
			IsLeader:     false,
			LeaderId:     s.raftNode.GetLeaderAddress(),
		}, nil
	}

	// 1. Replicate Heartbeat to Followers via Raft FSM
	cmd := FSMCommand{Action: "Heartbeat", ID: req.WorkerId}
	b, _ := json.Marshal(cmd)
	if err := s.raftNode.Raft.Apply(b, time.Second).Error(); err != nil {
		return nil, err
	}

	// 2. Leader updates PostgreSQL
	s.registry.Heartbeat(req.WorkerId)
	return &protocol.HeartbeatResponse{
		Acknowledged: true,
		IsLeader:     true,
	}, nil
}

func (s *GRPCServer) RequestTask(ctx context.Context, req *protocol.TaskRequest) (*protocol.TaskAssignment, error) {
	if !s.raftNode.IsLeader() {
		// Just return no task, the worker can handle leader redirects via Heartbeat/Register
		return &protocol.TaskAssignment{HasTask: false}, nil
	}

	task, err := queue.PullTask(s.db, req.WorkerId, int(req.CpuAvailable), int(req.RamAvailable))
	if err != nil {
		// No tasks available or db error
		return &protocol.TaskAssignment{HasTask: false}, nil
	}

	return &protocol.TaskAssignment{
		HasTask:  true,
		TaskId:   task.ID,
		JobId:    task.JobID,
		TaskType: string(task.Type),
		Payload:  task.Payload,
		CpuReq:   int32(task.CPUReq),
		RamReq:   int32(task.RAMReq),
	}, nil
}

func (s *GRPCServer) ReportTaskResult(ctx context.Context, req *protocol.TaskResultRequest) (*protocol.TaskResultResponse, error) {
	if !s.raftNode.IsLeader() {
		return &protocol.TaskResultResponse{Acknowledged: false}, nil
	}

	if req.Success {
		queue.MarkTaskCompleted(s.db, req.TaskId, req.WorkerId, req.ResultData)
	} else {
		queue.MarkTaskFailed(s.db, req.TaskId, req.WorkerId, req.ErrorMessage, 3)
	}

	return &protocol.TaskResultResponse{Acknowledged: true}, nil
}
