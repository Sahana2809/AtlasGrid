package scheduler

import (
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/atlasgrid/internal/registry"
	"github.com/hashicorp/raft"
	raftboltdb "github.com/hashicorp/raft-boltdb"
)

type RaftNode struct {
	Raft *raft.Raft
}

func SetupRaft(localID, bindAddr, raftDir string, reg *registry.Registry) (*RaftNode, error) {
	// Ensure the directory exists
	if err := os.MkdirAll(raftDir, 0700); err != nil {
		return nil, err
	}

	config := raft.DefaultConfig()
	config.LocalID = raft.ServerID(localID)

	// Setup Raft communication
	addr, err := net.ResolveTCPAddr("tcp", bindAddr)
	if err != nil {
		return nil, err
	}
	transport, err := raft.NewTCPTransport(bindAddr, addr, 3, 10*time.Second, os.Stderr)
	if err != nil {
		return nil, err
	}

	// Create log store
	logStore, err := raftboltdb.NewBoltStore(filepath.Join(raftDir, "raft-log.bolt"))
	if err != nil {
		return nil, err
	}

	// Create stable store
	stableStore, err := raftboltdb.NewBoltStore(filepath.Join(raftDir, "raft-stable.bolt"))
	if err != nil {
		return nil, err
	}

	// Create snapshot store
	snapshotStore, err := raft.NewFileSnapshotStore(raftDir, 1, os.Stderr)
	if err != nil {
		return nil, err
	}

	// Setup FSM
	fsm := &FSM{reg: reg}

	// Instantiate Raft node
	r, err := raft.NewRaft(config, fsm, logStore, stableStore, snapshotStore, transport)
	if err != nil {
		return nil, err
	}

	// Bootstrap cluster if we are the first node or starting fresh
	// In a real deployment, peers would join via an API.
	configuration := raft.Configuration{
		Servers: []raft.Server{
			{
				ID:      config.LocalID,
				Address: transport.LocalAddr(),
			},
		},
	}
	r.BootstrapCluster(configuration)

	log.Printf("Raft node %s initialized at %s", localID, bindAddr)
	return &RaftNode{Raft: r}, nil
}

// IsLeader checks if the current node is the Raft leader
func (rn *RaftNode) IsLeader() bool {
	return rn.Raft.State() == raft.Leader
}

// GetLeaderAddress returns the address of the current leader
func (rn *RaftNode) GetLeaderAddress() string {
	leaderAddr, _ := rn.Raft.LeaderWithID()
	return string(leaderAddr)
}
