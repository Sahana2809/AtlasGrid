# AtlasGrid - Distributed Compute Orchestrator

AtlasGrid is a highly resilient, fault-tolerant distributed compute scheduling and orchestration platform built in Go. It operates on a **pull-based worker architecture**, utilizing a **PostgreSQL-backed distributed task queue** and **HashiCorp Raft** for control plane consensus and leader election.

This project simulates enterprise-grade infrastructure systems (akin to Borg, Kubernetes, or Nomad), making it an excellent demonstration of distributed systems engineering.

---

## 🏗 System Architecture

The cluster consists of three primary components:
1. **Control Plane Schedulers**: A multi-node scheduler ring. Schedulers use HashiCorp Raft to elect a single Leader. The leader coordinates the database, manages the in-memory registry of active workers, and orchestrates the distributed queue.
2. **Compute Workers**: A pool of execution nodes that continuously request ("pull") tasks from the scheduler via gRPC based on their available CPU and RAM.
3. **PostgreSQL Distributed Queue**: Tasks are stored in PostgreSQL. To prevent race conditions across thousands of requests per second, AtlasGrid uses `FOR UPDATE SKIP LOCKED` to safely hand out database rows to workers.
4. **Lease Sweeper**: When a worker takes a task, it holds a "lease". If a worker crashes mid-execution (misses its heartbeat), the Lease Sweeper reclaims its tasks and pushes them back to the `PENDING` queue.
5. **Distributed Tracing**: All gRPC communication is intercepted and propagated using **OpenTelemetry**. Traces are exported to a centralized **Jaeger** backend, enabling live auto-generated dependency graphs and execution timeline analysis.

---

## 🚀 Getting Started (First-Time Users)

You need **Docker** and **Docker Compose** installed to run the cluster locally. 

### 1. Boot the Cluster
The entire cluster (PostgreSQL, 2 Schedulers, 3 Workers) is defined in a single Docker Compose file. To spin it up:

```bash
# Navigate to the project root
cd AtlasGrid

# Start the cluster in detached mode
docker compose -f deployments/docker-compose.yml up --build -d
```

### 2. Launch the Visual Dashboard
AtlasGrid comes with a premium, real-time React dashboard to visualize the cluster state. Open a new terminal and run:

```bash
cd AtlasGrid/ui
npm install
npm run dev
```
👉 Open your browser to **http://localhost:5173** to see the Schedulers, Raft Leader, Workers, and Queue Depth live.

---

## 🏎 Running a Benchmark (Injecting Tasks)

Once the cluster is running, you can inject tasks into the queue using the built-in benchmark CLI. The CLI will asynchronously queue the tasks, wait for the cluster to finish, and generate an End-to-End Latency Report.

Run this command from your host machine. It executes the benchmark CLI *inside* the `scheduler-1` container and injects 1,000 tasks directly into the Postgres queue.

```bash
docker compose -f deployments/docker-compose.yml exec scheduler-1 /app/benchmark --jobs 1000 -db "host=postgres user=postgres password=postgres dbname=atlasgrid port=5432 sslmode=disable"
```

Once all tasks are completed by the workers, the benchmark outputs a performance report:
```text
--- Benchmark Report ---
Scenario: baseline
Tasks completed: 1000
Total Duration: 27m33.8s
Execution Throughput: 0.60 tasks/sec
P50 Latency: 826.33s
P95 Latency: 1574.39s
P99 Latency: 1639.60s

Saved report to benchmark.json
```

---

## 🔍 Viewing Distributed Traces

AtlasGrid uses **OpenTelemetry** and **Jaeger** to track the exact lifecycle of every distributed task.

1. Navigate to **http://localhost:16686** to open the Jaeger UI.
2. Select `atlasgrid/worker` from the **Service** dropdown.
3. Click **Find Traces** to view the exact timeline breakdown of `RequestTask` -> `ExecuteTask` -> `ReportTaskResult`.
4. Click the **System Architecture** tab to view the auto-generated live dependency graph map of the microservices.

---

## 💥 Testing Fault Tolerance (Failover)

To verify the highly available nature of the orchestrator, you can deliberately kill a worker node while tasks are executing.

1. Inject 2,000 tasks using the benchmark command above.
2. Quickly open a new terminal and kill one of the active workers:
   ```bash
   docker compose -f deployments/docker-compose.yml kill worker-2
   ```
3. Look at the Dashboard:
   - `worker-2` will vanish from the active topology.
   - Any tasks that `worker-2` was actively processing will get stuck in the `LEASED` state.
   - After roughly 10 seconds, the Scheduler's **Lease Sweeper** will detect the dropped heartbeat, reclaim the abandoned tasks, and automatically push them back to the `PENDING` queue.
   - The remaining active workers (`worker-1` and `worker-3`) will seamlessly pick up the reclaimed tasks and finish the execution.

---

## 🛑 Stopping the System

When you are finished, you can safely spin down the entire cluster and remove the containers:

```bash
docker compose -f deployments/docker-compose.yml down
```
