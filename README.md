# AI Consensus POC

A distributed AI consensus system where a "brain" orchestrator supervises multiple child Claude instances, running tasks in parallel and synthesizing results through iterative feedback loops. Uses the Anthropic API directly for LLM calls.

## Architecture

```
                    ┌─────────────────┐
                    │     BRAIN       │◀──────────────────┐
                    │  (orchestrator) │                   │
                    └────────┬────────┘                   │
                             │                            │
            Assigns tasks    │                            │ Reviews output
                             ▼                            │ Decides next steps
         ┌───────────────────┼───────────────────┐        │
         │                   │                   │        │
    ┌────▼────┐        ┌────▼────┐        ┌────▼────┐    │
    │ Child 1 │        │ Child 2 │   ...  │ Child N │    │
    │         │        │         │        │         │    │
    └────┬────┘        └────┬────┘        └────┬────┘    │
         │                   │                   │        │
         └───────────────────┼───────────────────┘        │
                             │                            │
                      Results/Output ─────────────────────┘
```

## Features

- **Brain Orchestrator**: Breaks down tasks, assigns to children, reviews results
- **Scalable Child Agents**: Execute tasks in parallel using Anthropic SDK
- **Per-Child Model Configuration**: Configure different Claude models per child via dashboard
- **Quorum-based Consensus**: Requires majority of children to respond
- **Rigorous Consensus Analysis**: 4-step process to identify claims, compare agreement, and evaluate consensus strength
- **Feedback Loop**: Iterative refinement until goal is achieved (max 10 iterations)
- **Real-time Dashboard**: IRC-style chat log and neural network visualization
- **WebSocket Streaming**: Live updates of all agent communication
- **Kubernetes Native**: Single Deployment with replicas for easy scaling

## Screenshots

### Dashboard - Idle State
Initial view with brain and child nodes connected, ready to receive tasks.

![Dashboard Idle](docs/images/dashboard-idle.png)

### Dashboard - Processing Task
Task in progress with children actively processing subtasks.

![Dashboard Processing](docs/images/dashboard-processing.png)

### Dashboard - Multi-Iteration Consensus
Multiple iterations as the brain refines questions to reach consensus.

![Dashboard Iteration](docs/images/dashboard-iteration.png)

### Dashboard - Task Completed
Final consensus reached with synthesized result displayed.

![Dashboard Completed](docs/images/dashboard-completed.png)

### Child Configuration Dialog
Click on a child node to configure its Claude model.

![Child Config Dialog](docs/images/child-config-dialog.png)

## Prerequisites

- Go 1.23+
- Node.js 20+
- Docker
- Kubernetes (docker-desktop, minikube, or similar)
- Anthropic API key

## Quick Start

### 1. Clone and Install Dependencies

```bash
cd ai-consensus-poc
go mod tidy
```

### 2. Run Locally (Development)

```bash
# Terminal 1: Start brain service
ANTHROPIC_API_KEY=your_key go run ./cmd/brain

# Terminal 2-4: Start child services
ANTHROPIC_API_KEY=your_key POD_IP=127.0.0.1 PORT=8081 go run ./cmd/child
ANTHROPIC_API_KEY=your_key POD_IP=127.0.0.1 PORT=8082 go run ./cmd/child
ANTHROPIC_API_KEY=your_key POD_IP=127.0.0.1 PORT=8083 go run ./cmd/child

# Terminal 5: Start dashboard
cd web && npm install && npm run dev
```

### 3. Deploy to Kubernetes

```bash
# Build images
docker build -f Dockerfile.brain -t consensus-brain:v9 .
docker build -f Dockerfile.child -t consensus-child:v6 .

# Create namespace and secret
kubectl apply -f k8s/namespace.yaml
kubectl create secret generic claude-secrets \
  --namespace consensus \
  --from-literal=ANTHROPIC_API_KEY=$ANTHROPIC_API_KEY

# Deploy all services
kubectl apply -f k8s/

# Check status
kubectl get pods -n consensus

# Access dashboard
kubectl port-forward -n consensus svc/web 3000:80
# Open http://localhost:3000
```

### 4. Scale Children

```bash
# Scale to 10 children
kubectl scale deployment/child -n consensus --replicas=10

# Scale down to 3
kubectl scale deployment/child -n consensus --replicas=3
```

## API

### Brain Service (port 8080)

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/task` | POST | Submit a new task `{"prompt": "..."}` |
| `/task/{id}` | GET | Get task status |
| `/register` | POST | Child registration |
| `/heartbeat` | POST | Child heartbeat |
| `/children` | GET | List registered children |
| `/children/{id}/config` | PUT | Update child model `{"model": "..."}` |
| `/models` | GET | List available Claude models |
| `/ws` | WS | WebSocket for real-time events |
| `/health` | GET | Health check |

### Child Service (port 8081)

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/execute` | POST | Execute a subtask |
| `/health` | GET | Health check |

### Available Models

| Model ID | Name | Use Case |
|----------|------|----------|
| `claude-sonnet-4-20250514` | Claude Sonnet 4 | Default - balanced speed/intelligence |
| `claude-opus-4-20250514` | Claude Opus 4 | Complex reasoning tasks |
| `claude-haiku-3-5-20241022` | Claude Haiku 3.5 | Fast, simple tasks |

## Project Structure

```
ai-consensus-poc/
├── cmd/
│   ├── brain/          # Brain orchestrator service
│   └── child/          # Child agent service
├── internal/
│   ├── api/            # Shared API types
│   ├── claude/         # Anthropic SDK wrapper
│   ├── events/         # Event bus for broadcasting
│   └── websocket/      # WebSocket connection manager
├── web/                # React dashboard
├── k8s/                # Kubernetes manifests
│   ├── namespace.yaml
│   ├── brain.yaml
│   ├── children.yaml   # Single deployment with replicas
│   └── web.yaml
├── Dockerfile.brain
├── Dockerfile.child
└── CLAUDE.md           # Detailed project documentation
```

## Testing

```bash
# Run all tests
go test ./...

# With coverage
go test -cover ./...

# Frontend tests
cd web && npm test
```

## Configuration

### Brain Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `ANTHROPIC_API_KEY` | Anthropic API key | Required |
| `PORT` | HTTP port | `8080` |
| `HEARTBEAT_TIMEOUT` | Stale child removal time | `30s` |
| `VERSION` | Service version | `1.0.0` |

### Child Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `ANTHROPIC_API_KEY` | Anthropic API key | Required |
| `POD_IP` | Pod IP for registration | `127.0.0.1` |
| `PORT` | HTTP port | `8081` |
| `BRAIN_URL` | Brain service URL | `http://localhost:8080` |
| `HEARTBEAT_INTERVAL` | Heartbeat frequency | `10s` |

## How It Works

1. **Task Submission**: User submits a prompt to the brain (displayed in Communication Log)
2. **Task Breakdown**: Brain uses Claude to break the task into subtasks
3. **Parallel Execution**: Subtasks dispatched to all registered children (using their configured models)
4. **Quorum Wait**: Brain waits for majority of children to respond
5. **Consensus Analysis**: Brain performs rigorous 4-step analysis:
   - Identify key claims from each response
   - Compare agreement levels across children
   - Evaluate consensus strength (strong/moderate/weak)
   - Decide whether to synthesize or iterate
6. **Iteration**: If consensus not reached, brain creates refined questions targeting disagreements
7. **Completion**: Final answer returned after consensus or max iterations

### Dashboard Interaction

- Click on **brain node**: View brain status information
- Click on **child node**: Open configuration dialog to change model

## License

MIT

## Credits

- Inspired by [One Agent Isn't Enough](https://benr.build/blog/one-agent-isnt-enough)
- Uses [Anthropic Go SDK](https://github.com/anthropics/anthropic-sdk-go)
