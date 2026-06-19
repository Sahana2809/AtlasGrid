import { useEffect, useState } from 'react';
import './index.css';

function App() {
  const [cluster, setCluster] = useState({ leader: '', isLeader: false, workers: {} });
  const [tasks, setTasks] = useState({ counts: [], recent: [] });

  const fetchState = async () => {
    try {
      // Connect to scheduler-1 exposed on 8080
      const clusterRes = await fetch('http://localhost:8080/api/cluster');
      if (clusterRes.ok) setCluster(await clusterRes.json());
      
      const tasksRes = await fetch('http://localhost:8080/api/tasks');
      if (tasksRes.ok) setTasks(await tasksRes.json());
    } catch (e) {
      console.error("Failed to fetch cluster state", e);
    }
  };

  useEffect(() => {
    fetchState();
    const interval = setInterval(fetchState, 1000);
    return () => clearInterval(interval);
  }, []);

  const getCount = (state) => {
    const c = tasks.counts?.find(x => x.State === state);
    return c ? c.Count : 0;
  };

  return (
    <>
      <div className="bg-gradient"></div>
      <div className="dashboard">
        <header>
          <h1>AtlasGrid Orchestrator</h1>
          <div style={{ display: 'flex', alignItems: 'center' }}>
            <div className="live-indicator"></div>
            <span style={{ color: 'var(--text-muted)' }}>Live</span>
          </div>
        </header>

        <div className="metrics-grid">
          <div className="card">
            <div className="metric-title">Tasks Pending</div>
            <div className="metric-value">{getCount('PENDING')}</div>
          </div>
          <div className="card">
            <div className="metric-title">Tasks Running</div>
            <div className="metric-value">{getCount('LEASED')}</div>
          </div>
          <div className="card">
            <div className="metric-title">Tasks Completed</div>
            <div className="metric-value">{getCount('COMPLETED')}</div>
          </div>
          <div className="card">
            <div className="metric-title">Active Workers</div>
            <div className="metric-value">{Object.keys(cluster.workers || {}).length}</div>
          </div>
        </div>

        <div className="main-content">
          <div className="card">
            <h2 className="section-title">Cluster Topology</h2>
            <div className="node-list">
              {/* Scheduler representation */}
              <div className={`node-item ${cluster.isLeader ? 'leader' : ''}`}>
                <div>
                  <div className="node-name">Scheduler (Node 1)</div>
                  <div className="node-meta">Control Plane • API Gateway</div>
                </div>
                {cluster.isLeader && <span className="badge leader">Raft Leader</span>}
              </div>

              {/* Workers */}
              {Object.entries(cluster.workers || {}).map(([id, worker]) => (
                <div key={id} className="node-item">
                  <div>
                    <div className="node-name">{worker.Hostname || id}</div>
                    <div className="node-meta">
                      CPU: {worker.CPUAvail} Cores • RAM: {worker.RAMAvail} MB
                    </div>
                  </div>
                  <span className="badge">Active</span>
                </div>
              ))}
              {Object.keys(cluster.workers || {}).length === 0 && (
                <div style={{color: 'var(--text-muted)', fontStyle: 'italic'}}>No workers registered yet.</div>
              )}
            </div>
          </div>

          <div className="card">
            <h2 className="section-title">Execution Log</h2>
            <div className="task-list">
              {tasks.recent?.map(task => (
                <div key={task.ID} className="task-item">
                  <div>
                    <div className="task-id">{task.ID.split('-')[0]}...{task.ID.split('-')[4]}</div>
                    <div className="node-meta">{task.Type}</div>
                  </div>
                  <div>
                    <div className={`task-state-${task.State}`} style={{fontWeight: 600, fontSize: '0.9rem'}}>
                      {task.State}
                    </div>
                    {task.WorkerID && <div className="node-meta" style={{fontSize: '0.7rem'}}>{task.WorkerID}</div>}
                  </div>
                </div>
              ))}
              {(!tasks.recent || tasks.recent.length === 0) && (
                <div style={{color: 'var(--text-muted)', fontStyle: 'italic'}}>No tasks in database.</div>
              )}
            </div>
          </div>
        </div>
      </div>
    </>
  );
}

export default App;
