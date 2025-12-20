# AI Consensus POC - Project Knowledge

## Overview
A distributed AI consensus system where a "brain" orchestrator coordinates multiple "child" Claude instances to solve tasks through parallel execution and iterative refinement. Uses the Anthropic API directly for LLM calls.

## Architecture

```
Browser (Dashboard) <--WebSocket--> Brain (Go :8080) <--HTTP--> Children (Go :8081)
                                         |
                                         v
                                   Anthropic API
```

### Services
- **Brain** (`cmd/brain/main.go`): Orchestrator service on port 8080
  - REST API for tasks, registration, heartbeat
  - WebSocket for real-time event streaming to dashboard
  - Coordinates children, synthesizes results using Claude
  - Requires quorum (majority) of children to respond

- **Child** (`cmd/child/main.go`): Worker agents on port 8081
  - Register with brain on startup using pod IP
  - Send heartbeats every 10s (configurable via `HEARTBEAT_INTERVAL`)
  - Execute subtasks using Anthropic SDK directly
  - Report results back to brain

- **Web Dashboard** (`web/`): React + TypeScript + Vite
  - Neural network visualization (D3.js force-directed graph)
  - IRC-style chat log showing all messages
  - Real-time updates via WebSocket

## Key Configuration

### Brain Environment Variables
- `PORT`: HTTP port (default: 8080)
- `HEARTBEAT_TIMEOUT`: Time before stale child removal (default: 30s)
- `VERSION`: Service version
- `ANTHROPIC_API_KEY`: API key for Claude

### Child Environment Variables
- `POD_IP`: Pod IP address for registration (set via K8s downward API)
- `BRAIN_URL`: Brain service URL (default: http://localhost:8080)
- `PORT`: HTTP port (default: 8081)
- `HEARTBEAT_INTERVAL`: Heartbeat frequency (default: 10s)
- `ANTHROPIC_API_KEY`: API key for Claude

## Running Locally

```bash
# Build
go build ./cmd/brain && go build ./cmd/child

# Start brain
ANTHROPIC_API_KEY=your-key HEARTBEAT_TIMEOUT=30s ./brain

# Start children (in separate terminals)
ANTHROPIC_API_KEY=your-key POD_IP=127.0.0.1 PORT=8081 ./child
ANTHROPIC_API_KEY=your-key POD_IP=127.0.0.1 PORT=8082 ./child
ANTHROPIC_API_KEY=your-key POD_IP=127.0.0.1 PORT=8083 ./child

# Start dashboard
cd web && npm run dev
```

## Running on Kubernetes

### Build and Deploy

```bash
# Build Docker images
docker build -t consensus-brain:v4 -f Dockerfile.brain .
docker build -t consensus-child:v5 -f Dockerfile.child .

# Create namespace and secrets
kubectl apply -f k8s/namespace.yaml
kubectl create secret generic claude-secrets \
  --from-literal=ANTHROPIC_API_KEY=your-key \
  -n consensus

# Deploy services
kubectl apply -f k8s/brain.yaml
kubectl apply -f k8s/children.yaml
kubectl apply -f k8s/web.yaml
```

### Scaling Children

Children run as a single Deployment with replicas for easy scaling:

```bash
# Scale to 10 children
kubectl scale deployment/child -n consensus --replicas=10

# Scale down to 3
kubectl scale deployment/child -n consensus --replicas=3

# Check current replicas
kubectl get deployment/child -n consensus
```

### Check Status

```bash
# View all pods
kubectl get pods -n consensus

# Check registered children
kubectl exec deployment/brain -n consensus -- \
  wget -qO- http://localhost:8080/children

# View brain logs
kubectl logs deployment/brain -n consensus --tail=50

# Submit a test task
kubectl exec deployment/brain -n consensus -- \
  wget -qO- --post-data='{"prompt":"What is 2+2?"}' \
  --header='Content-Type: application/json' \
  http://localhost:8080/task
```

## API Endpoints

### Brain
- `POST /task` - Create new task `{"prompt": "..."}`
- `GET /task/{id}` - Get task status
- `POST /register` - Child registration `{"child_id": "...", "url": "..."}`
- `POST /heartbeat` - Child heartbeat `{"child_id": "..."}`
- `GET /children` - List registered children
- `PUT /children/{id}/config` - Update child configuration `{"model": "..."}`
- `GET /models` - List available models
- `GET /ws` - WebSocket for real-time events
- `GET /health` - Health check

### Child
- `POST /execute` - Execute subtask (supports `model` field for per-child configuration)
- `GET /health` - Health check

## Available Models

The brain supports configuring different Claude models per child:

| Model ID | Name | Description |
|----------|------|-------------|
| `claude-sonnet-4-20250514` | Claude Sonnet 4 | Best balance of speed and intelligence (default) |
| `claude-opus-4-20250514` | Claude Opus 4 | Most capable model for complex tasks |
| `claude-haiku-3-5-20241022` | Claude Haiku 3.5 | Fastest model for simple tasks |

Models can be changed via the dashboard by clicking on a child node in the neural graph.

## WebSocket Events

Events sent to dashboard clients:
- `message` - Communication between brain/children
- `node_update` - Node state changes (activity, status)
- `edge_update` - Edge strength changes
- `task_start` / `task_end` - Task lifecycle
- `iteration` - Feedback loop iterations
- `child_removed` - Child disconnected (heartbeat timeout)
- `error` - Error events

## Project Structure

```
ai-consensus-poc/
├── cmd/
│   ├── brain/main.go      # Brain orchestrator
│   └── child/main.go      # Child worker
├── internal/
│   ├── api/types.go       # Shared API types
│   ├── claude/client.go   # Anthropic SDK wrapper
│   ├── events/            # Event bus and types
│   └── websocket/hub.go   # WebSocket connection manager
├── k8s/
│   ├── namespace.yaml     # Kubernetes namespace
│   ├── brain.yaml         # Brain deployment and service
│   ├── children.yaml      # Child deployment (replicas) and headless service
│   └── web.yaml           # Dashboard deployment and service
├── web/                   # React dashboard
│   ├── src/
│   │   ├── components/    # ChatLog, NeuralGraph, TaskPanel, NodeInfo, ChildConfigDialog
│   │   ├── hooks/         # useWebSocket
│   │   └── types/         # TypeScript event types
│   └── vite.config.ts     # Proxy config for /api and /ws
├── Dockerfile.brain       # Brain container image
├── Dockerfile.child       # Child container image
└── CLAUDE.md              # This file
```

## Dynamic Child Registration

Children register dynamically with the brain:
1. Child starts and calls `POST /register` with its pod hostname and IP-based URL
2. Brain adds child to registry and publishes `node_update` event
3. Child sends heartbeats every `HEARTBEAT_INTERVAL`
4. If heartbeat missed for `HEARTBEAT_TIMEOUT`, brain removes child and publishes `child_removed` event
5. Dashboard updates visualization in real-time

Pod names (e.g., `child-dbf65564d-4zfjh`) are used as unique identifiers in the UI.

## Consensus Mechanism

1. Brain receives a task and displays it in the Communication Log
2. Brain breaks the task into subtasks using Claude
3. Subtasks are dispatched to all registered children (each using its configured model)
4. Brain waits for quorum (majority) of children to respond
5. Brain performs rigorous consensus analysis:
   - Identifies key claims and facts from each response
   - Compares agreement levels across children
   - Evaluates consensus strength
   - Synthesizes final answer if consensus reached
6. If consensus not reached, brain creates refined subtasks targeting disagreements
7. Maximum 10 iterations before timeout

### Consensus Analysis

The brain uses a 4-step analysis process:
1. **Identify Claims**: Extract key facts from each child response
2. **Compare Agreement**: Check which claims have majority support
3. **Evaluate Strength**: Rate consensus as strong (>80%), moderate (50-80%), or weak (<50%)
4. **Decide**: Either return synthesized answer or iterate with refined questions

## Frontend Notes

- Dashboard fetches `/api/children` on WebSocket connect to sync existing children
- Vite proxy: `/api/*` -> `http://localhost:8080`, `/ws` -> `ws://localhost:8080`
- Neural graph uses D3.js force simulation with dynamic node/edge addition
- Nodes pulse based on activity level, edges thicken with message count
- Clicking brain node shows NodeInfo panel with status
- Clicking child node opens ChildConfigDialog for model selection
- Communication Log shows task prompt before "Planning subtasks..." message

## Development

### Run Tests
```bash
go test ./...
```

### Update Dependencies
```bash
go mod tidy
```

## MCP Servers

To add Chrome DevTools MCP for browser debugging:
```bash
claude mcp add chrome-devtools -- npx chrome-devtools-mcp@latest
```

Note: MCP servers may require restarting Claude Code to take effect.
