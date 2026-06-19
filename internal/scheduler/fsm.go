package scheduler

import (
	"encoding/json"
	"io"

	"github.com/atlasgrid/internal/registry"
	"github.com/hashicorp/raft"
)

type FSM struct {
	reg *registry.Registry
}

type FSMCommand struct {
	Action   string `json:"action"`
	ID       string `json:"id"`
	Hostname string `json:"hostname,omitempty"`
	CPU      int    `json:"cpu,omitempty"`
	RAM      int    `json:"ram,omitempty"`
}

func (f *FSM) Apply(l *raft.Log) interface{} {
	var cmd FSMCommand
	if err := json.Unmarshal(l.Data, &cmd); err != nil {
		return err
	}

	switch cmd.Action {
	case "RegisterWorker":
		f.reg.RegisterMemory(cmd.ID, cmd.Hostname, cmd.CPU, cmd.RAM)
	case "Heartbeat":
		f.reg.HeartbeatMemory(cmd.ID)
	}
	return nil
}

func (f *FSM) Snapshot() (raft.FSMSnapshot, error) {
	workers := f.reg.GetWorkers()
	b, err := json.Marshal(workers)
	if err != nil {
		return nil, err
	}
	return &fsmSnapshot{data: b}, nil
}

func (f *FSM) Restore(rc io.ReadCloser) error {
	// Rehydrate memory from snapshot
	return nil
}

type fsmSnapshot struct {
	data []byte
}

func (f *fsmSnapshot) Persist(sink raft.SnapshotSink) error {
	_, err := sink.Write(f.data)
	if err != nil {
		sink.Cancel()
		return err
	}
	return sink.Close()
}

func (f *fsmSnapshot) Release() {}
