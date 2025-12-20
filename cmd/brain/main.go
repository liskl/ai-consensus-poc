// Package main implements the brain orchestrator service for the consensus system.
// The brain receives tasks, breaks them down into subtasks, dispatches to children,
// reviews results, and iterates until the goal is achieved.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/liskl/ai-consensus-poc/internal/api"
	"github.com/liskl/ai-consensus-poc/internal/claude"
	"github.com/liskl/ai-consensus-poc/internal/events"
	"github.com/liskl/ai-consensus-poc/internal/websocket"
)

// Config holds the brain service configuration.
type Config struct {
	// Port is the port for the REST API.
	Port string
	// MaxIterations is the maximum number of feedback loop iterations.
	MaxIterations int
	// Version is the service version.
	Version string
	// HeartbeatTimeout is how long before a child is considered stale (default 30s).
	HeartbeatTimeout time.Duration
}

// DefaultModel is the default Claude model for new children.
const DefaultModel = "claude-sonnet-4-20250514"

// AvailableModels lists the Claude models available for selection.
var AvailableModels = []api.ModelInfo{
	{ID: "claude-sonnet-4-20250514", Name: "Claude Sonnet 4", Description: "Best balance of speed and intelligence"},
	{ID: "claude-opus-4-20250514", Name: "Claude Opus 4", Description: "Most capable model for complex tasks"},
	{ID: "claude-haiku-3-5-20241022", Name: "Claude Haiku 3.5", Description: "Fastest model for simple tasks"},
}

// TaskState tracks the state of a running task.
type TaskState struct {
	ID          string
	Prompt      string
	Status      string
	Result      string
	Iteration   int
	StartedAt   time.Time
	CompletedAt time.Time
	Error       string

	// pendingResults tracks which subtasks we're waiting for
	pendingResults map[string]bool
	// results holds the child results
	results []api.ChildResult
	// mu protects the state
	mu sync.Mutex
}

// Server is the brain orchestrator HTTP server.
type Server struct {
	config       Config
	claudeClient claude.Executor
	httpClient   *http.Client
	eventBus     *events.Bus
	wsHub        *websocket.Hub
	router       chi.Router

	// tasks tracks all active tasks
	tasks map[string]*TaskState
	// tasksMu protects the tasks map
	tasksMu sync.RWMutex

	// children tracks registered child agents
	children map[string]*api.RegisteredChild
	// childrenMu protects the children map
	childrenMu sync.RWMutex

	// edgeCounts tracks message counts between nodes for visualization
	edgeCounts map[string]int
	edgeMu     sync.Mutex
}

// NewServer creates a new brain server.
func NewServer(config Config) *Server {
	eventBus := events.NewBus()
	wsHub := websocket.NewHub(eventBus)

	s := &Server{
		config:       config,
		claudeClient: claude.NewClient().WithTimeout(5 * time.Minute),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		eventBus:   eventBus,
		wsHub:      wsHub,
		tasks:      make(map[string]*TaskState),
		children:   make(map[string]*api.RegisteredChild),
		edgeCounts: make(map[string]int),
	}
	s.setupRoutes()
	return s
}

// setupRoutes configures the HTTP routes.
func (s *Server) setupRoutes() {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(10 * time.Minute))

	// CORS for dashboard
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	// Routes
	r.Get("/health", s.handleHealth)
	r.Post("/register", s.handleRegister)
	r.Post("/heartbeat", s.handleHeartbeat)
	r.Get("/children", s.handleListChildren)
	r.Put("/children/{id}/config", s.handleUpdateChildConfig)
	r.Get("/models", s.handleListModels)
	r.Post("/task", s.handleCreateTask)
	r.Get("/task/{id}", s.handleGetTask)
	r.Post("/result", s.handleResult)
	r.Get("/ws", s.wsHub.Handler())

	s.router = r
}

// handleHealth returns the health status of the brain service.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	resp := api.HealthResponse{
		Status:  "ok",
		Service: "brain",
		Version: s.config.Version,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleRegister handles child agent registration.
func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req api.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.ChildID == "" || req.URL == "" {
		http.Error(w, "child_id and url are required", http.StatusBadRequest)
		return
	}

	now := time.Now()
	child := &api.RegisteredChild{
		ChildID:      req.ChildID,
		URL:          req.URL,
		Model:        DefaultModel, // Default model for new children
		RegisteredAt: now,
		LastSeen:     now,
	}

	s.childrenMu.Lock()
	s.children[req.ChildID] = child
	childCount := len(s.children)
	s.childrenMu.Unlock()

	log.Printf("Child registered: %s at %s (total: %d)", req.ChildID, req.URL, childCount)

	// Publish node update for the new child
	s.publishNodeUpdate(req.ChildID, events.NodeTypeChild, 0.3, events.NodeStatusIdle, "")

	resp := api.RegisterResponse{
		Status:  "ok",
		Message: fmt.Sprintf("Registered as %s", req.ChildID),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleListChildren returns the list of registered children.
func (s *Server) handleListChildren(w http.ResponseWriter, r *http.Request) {
	s.childrenMu.RLock()
	children := make([]*api.RegisteredChild, 0, len(s.children))
	for _, child := range s.children {
		children = append(children, child)
	}
	s.childrenMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(children)
}

// handleUpdateChildConfig updates a child's configuration (e.g., model).
func (s *Server) handleUpdateChildConfig(w http.ResponseWriter, r *http.Request) {
	childID := chi.URLParam(r, "id")

	var req api.ChildConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate model
	validModel := false
	for _, m := range AvailableModels {
		if m.ID == req.Model {
			validModel = true
			break
		}
	}
	if !validModel {
		http.Error(w, "Invalid model", http.StatusBadRequest)
		return
	}

	s.childrenMu.Lock()
	child, ok := s.children[childID]
	if ok {
		child.Model = req.Model
	}
	s.childrenMu.Unlock()

	if !ok {
		http.Error(w, "Child not found", http.StatusNotFound)
		return
	}

	log.Printf("Updated child %s model to %s", childID, req.Model)

	resp := api.ChildConfigResponse{
		Status:  "ok",
		ChildID: childID,
		Model:   req.Model,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleListModels returns the list of available Claude models.
func (s *Server) handleListModels(w http.ResponseWriter, r *http.Request) {
	resp := api.AvailableModelsResponse{
		Models: AvailableModels,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HeartbeatRequest is the request body for heartbeat.
type HeartbeatRequest struct {
	ChildID string `json:"child_id"`
}

// handleHeartbeat updates a child's last seen time.
func (s *Server) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	var req HeartbeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.ChildID == "" {
		http.Error(w, "child_id is required", http.StatusBadRequest)
		return
	}

	s.childrenMu.Lock()
	child, ok := s.children[req.ChildID]
	if ok {
		child.LastSeen = time.Now()
	}
	s.childrenMu.Unlock()

	if !ok {
		http.Error(w, "Child not registered", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// cleanupStaleChildren removes children that haven't sent a heartbeat within the timeout.
func (s *Server) cleanupStaleChildren() {
	ticker := time.NewTicker(s.config.HeartbeatTimeout / 2)
	defer ticker.Stop()

	for range ticker.C {
		var removedChildren []string

		s.childrenMu.Lock()
		now := time.Now()
		for id, child := range s.children {
			if now.Sub(child.LastSeen) > s.config.HeartbeatTimeout {
				log.Printf("Removing stale child: %s (last seen: %v ago)", id, now.Sub(child.LastSeen))
				delete(s.children, id)
				removedChildren = append(removedChildren, id)
			}
		}
		s.childrenMu.Unlock()

		// Publish child_removed events outside the lock
		for _, id := range removedChildren {
			s.eventBus.PublishChildRemoved(id, "heartbeat timeout")
		}
	}
}

// getRegisteredChildren returns a snapshot of registered children.
func (s *Server) getRegisteredChildren() []*api.RegisteredChild {
	s.childrenMu.RLock()
	defer s.childrenMu.RUnlock()

	children := make([]*api.RegisteredChild, 0, len(s.children))
	for _, child := range s.children {
		children = append(children, child)
	}
	return children
}

// handleCreateTask creates a new consensus task.
func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req api.TaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Prompt == "" {
		http.Error(w, "Prompt is required", http.StatusBadRequest)
		return
	}

	taskID := uuid.New().String()

	state := &TaskState{
		ID:             taskID,
		Prompt:         req.Prompt,
		Status:         api.StatusStarted,
		StartedAt:      time.Now(),
		pendingResults: make(map[string]bool),
	}

	s.tasksMu.Lock()
	s.tasks[taskID] = state
	s.tasksMu.Unlock()

	log.Printf("Created task %s: %s", taskID, truncate(req.Prompt, 100))

	// Publish task start event
	s.eventBus.PublishTaskStart(taskID, req.Prompt)
	s.publishNodeUpdate("brain", events.NodeTypeBrain, 1.0, events.NodeStatusProcessing, taskID)

	// Start processing in background
	go s.processTask(state)

	resp := api.TaskResponse{
		TaskID: taskID,
		Status: api.StatusStarted,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleGetTask returns the status of a task.
func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")

	s.tasksMu.RLock()
	state, ok := s.tasks[taskID]
	s.tasksMu.RUnlock()

	if !ok {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	state.mu.Lock()
	resp := api.TaskStatusResponse{
		TaskID:    state.ID,
		Status:    state.Status,
		Result:    state.Result,
		Iteration: state.Iteration,
		Error:     state.Error,
		CreatedAt: state.StartedAt,
		UpdatedAt: state.CompletedAt,
	}
	state.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleResult receives a result from a child agent.
func (s *Server) handleResult(w http.ResponseWriter, r *http.Request) {
	var result api.ChildResult
	if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("Received result from %s for task %s", result.ChildID, result.TaskID)

	s.tasksMu.RLock()
	state, ok := s.tasks[result.TaskID]
	s.tasksMu.RUnlock()

	if !ok {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	// Publish message event (don't truncate for dashboard display)
	content := result.Response
	if result.Error != "" {
		content = "ERROR: " + result.Error
	}
	s.publishMessage(result.ChildID, "brain", content, result.TaskID, state.Iteration)

	// Update edge
	s.updateEdge(result.ChildID, "brain")

	// Update child node status
	status := events.NodeStatusComplete
	if result.Error != "" {
		status = events.NodeStatusError
	}
	s.publishNodeUpdate(result.ChildID, events.NodeTypeChild, 0.5, status, result.TaskID)

	// Store the result
	state.mu.Lock()
	state.results = append(state.results, result)
	delete(state.pendingResults, result.SubtaskID)
	state.mu.Unlock()

	w.WriteHeader(http.StatusAccepted)
}

// processTask runs the main task processing loop.
func (s *Server) processTask(state *TaskState) {
	log.Printf("Processing task %s", state.ID)

	for iteration := 1; iteration <= s.config.MaxIterations; iteration++ {
		state.mu.Lock()
		state.Iteration = iteration
		state.Status = api.StatusProcessing
		state.results = nil
		state.mu.Unlock()

		log.Printf("Task %s iteration %d", state.ID, iteration)

		// On first iteration, publish the original task to the communication log
		if iteration == 1 {
			s.publishMessage("user", "brain", fmt.Sprintf("TASK: %s", state.Prompt), state.ID, iteration)
		}

		// Publish iteration event
		s.eventBus.PublishIteration(state.ID, iteration, len(s.getRegisteredChildren()))

		// Plan subtasks using Claude
		subtasks, err := s.planSubtasks(state.ID, state.Prompt, iteration, state.results)
		if err != nil {
			s.completeTask(state, false, "", err.Error())
			return
		}

		// Dispatch to children
		if err := s.dispatchToChildren(state, subtasks); err != nil {
			s.completeTask(state, false, "", err.Error())
			return
		}

		// Wait for all results
		if err := s.waitForResults(state, len(subtasks)); err != nil {
			s.completeTask(state, false, "", err.Error())
			return
		}

		// Review results
		decision, err := s.reviewResults(state)
		if err != nil {
			s.completeTask(state, false, "", err.Error())
			return
		}

		if decision.Done {
			s.completeTask(state, true, decision.FinalAnswer, "")
			return
		}

		// Publish iteration decision to communication log
		s.publishMessage("brain", "all", fmt.Sprintf("Needs more work: %s", decision.Reasoning), state.ID, iteration)
		log.Printf("Task %s needs more work: %s", state.ID, decision.Reasoning)
	}

	s.completeTask(state, false, "", "Max iterations reached")
}

// planSubtasks uses Claude to break down the task into subtasks.
// Ensures at least a quorum of children are assigned tasks.
func (s *Server) planSubtasks(taskID, prompt string, iteration int, previousResults []api.ChildResult) ([]api.ExecuteRequest, error) {
	var planPrompt string
	numChildren := len(s.getRegisteredChildren())
	if numChildren == 0 {
		return nil, fmt.Errorf("no children registered")
	}
	quorum := (numChildren / 2) + 1 // Majority quorum

	if iteration == 1 {
		planPrompt = fmt.Sprintf(`You are the BRAIN orchestrating %d child AI agents.

GOAL: %s

Break this down into at least %d parallel subtasks (quorum required).
You can create up to %d subtasks if needed.
Each child should work on the same core problem or different aspects.

Output JSON array only:
[
  {"instruction": "specific task for child 1"},
  {"instruction": "specific task for child 2"},
  ...
]`, numChildren, prompt, quorum, numChildren)
	} else {
		var resultsText strings.Builder
		for _, r := range previousResults {
			if r.Error != "" {
				resultsText.WriteString(fmt.Sprintf("Child %s ERROR: %s\n", r.ChildID, r.Error))
			} else {
				resultsText.WriteString(fmt.Sprintf("Child %s: %s\n", r.ChildID, truncate(r.Response, 500)))
			}
		}

		planPrompt = fmt.Sprintf(`You are the BRAIN orchestrating %d child AI agents.

GOAL: %s

ITERATION: %d

PREVIOUS RESULTS:
%s

Based on the previous results, create at least %d follow-up tasks (quorum required).
Focus on areas where children diverged or made errors.

Output JSON array only:
[
  {"instruction": "refined task for child 1"},
  {"instruction": "refined task for child 2"},
  ...
]`, numChildren, prompt, iteration, resultsText.String(), quorum)
	}

	s.publishMessage("brain", "all", "Planning subtasks...", taskID, iteration)

	resp, err := s.claudeClient.Execute(context.Background(), planPrompt)
	if err != nil {
		return nil, fmt.Errorf("plan subtasks: %w", err)
	}

	// Parse JSON from response (handle markdown code blocks)
	var instructions []struct {
		Instruction string `json:"instruction"`
	}

	// Extract JSON from the response, stripping markdown if present
	jsonStr := extractJSON(resp.Text, "[", "]")
	if jsonStr == "" {
		return nil, fmt.Errorf("no JSON array found in response: %s", truncate(resp.Text, 200))
	}

	if err := json.Unmarshal([]byte(jsonStr), &instructions); err != nil {
		return nil, fmt.Errorf("parse subtasks JSON: %w (got: %s)", err, truncate(jsonStr, 200))
	}

	// Ensure we have at least a quorum of tasks
	if len(instructions) < quorum && len(instructions) > 0 {
		// Duplicate tasks to reach quorum
		log.Printf("Only %d subtasks returned, padding to quorum of %d", len(instructions), quorum)
		originalLen := len(instructions)
		for len(instructions) < quorum {
			// Cycle through original instructions
			idx := (len(instructions) - originalLen) % originalLen
			instructions = append(instructions, instructions[idx])
		}
	}

	// Cap at number of children
	if len(instructions) > numChildren {
		instructions = instructions[:numChildren]
	}

	subtasks := make([]api.ExecuteRequest, len(instructions))
	for i, inst := range instructions {
		subtasks[i] = api.ExecuteRequest{
			TaskID:      taskID,
			SubtaskID:   fmt.Sprintf("%s-%d-%d", taskID[:8], iteration, i+1),
			Instruction: inst.Instruction,
			Iteration:   iteration,
		}
	}

	log.Printf("Created %d subtasks (quorum: %d, max: %d)", len(subtasks), quorum, numChildren)
	return subtasks, nil
}

// dispatchToChildren sends subtasks to registered child services.
func (s *Server) dispatchToChildren(state *TaskState, subtasks []api.ExecuteRequest) error {
	children := s.getRegisteredChildren()
	if len(children) == 0 {
		return fmt.Errorf("no children registered")
	}

	state.mu.Lock()
	// Reset results for this iteration
	state.results = nil
	state.pendingResults = make(map[string]bool)
	for _, st := range subtasks {
		state.pendingResults[st.SubtaskID] = true
	}
	state.mu.Unlock()

	log.Printf("Dispatching %d subtasks to %d registered children", len(subtasks), len(children))

	for i, subtask := range subtasks {
		if i >= len(children) {
			break
		}

		child := children[i]

		// Update child node to processing
		s.publishNodeUpdate(child.ChildID, events.NodeTypeChild, 1.0, events.NodeStatusProcessing, state.ID)

		// Publish message event (don't truncate for dashboard display)
		s.publishMessage("brain", child.ChildID, subtask.Instruction, state.ID, state.Iteration)
		s.updateEdge("brain", child.ChildID)

		// Set the model for this subtask based on child's configuration
		subtask.Model = child.Model

		data, err := json.Marshal(subtask)
		if err != nil {
			return fmt.Errorf("marshal subtask: %w", err)
		}

		url := fmt.Sprintf("%s/execute", child.URL)
		resp, err := s.httpClient.Post(url, "application/json", bytes.NewReader(data))
		if err != nil {
			log.Printf("Failed to dispatch to %s: %v", child.ChildID, err)
			continue
		}
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
			log.Printf("Child %s returned status %d", child.ChildID, resp.StatusCode)
		}

		// Update last seen time
		s.childrenMu.Lock()
		if c, ok := s.children[child.ChildID]; ok {
			c.LastSeen = time.Now()
		}
		s.childrenMu.Unlock()
	}

	return nil
}

// waitForResults waits for at least quorum children to report back.
func (s *Server) waitForResults(state *TaskState, expectedCount int) error {
	timeout := time.After(10 * time.Minute)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	quorum := (expectedCount / 2) + 1
	log.Printf("Waiting for results: expected=%d, quorum=%d", expectedCount, quorum)

	for {
		select {
		case <-timeout:
			return fmt.Errorf("timeout waiting for results")
		case <-ticker.C:
			state.mu.Lock()
			pending := len(state.pendingResults)
			received := len(state.results)
			state.mu.Unlock()

			log.Printf("Results status: received=%d, pending=%d, quorum=%d", received, pending, quorum)

			// Wait for at least quorum responses
			if received >= quorum {
				log.Printf("Quorum reached with %d results", received)
				return nil
			}

			// Also complete if all results are in
			if pending == 0 {
				log.Printf("All %d results received", received)
				return nil
			}
		}
	}
}

// reviewResults uses Claude to analyze child results and decide next steps.
func (s *Server) reviewResults(state *TaskState) (*api.BrainDecision, error) {
	state.mu.Lock()
	results := state.results
	state.mu.Unlock()

	// Count successful vs failed responses
	successCount := 0
	errorCount := 0
	var resultsText strings.Builder
	for _, r := range results {
		if r.Error != "" {
			errorCount++
			resultsText.WriteString(fmt.Sprintf("Child %s ERROR: %s\n\n", r.ChildID, r.Error))
		} else {
			successCount++
			resultsText.WriteString(fmt.Sprintf("Child %s:\n%s\n\n", r.ChildID, r.Response))
		}
	}

	totalChildren := len(results)
	quorum := (totalChildren / 2) + 1

	reviewPrompt := fmt.Sprintf(`You are the BRAIN orchestrator responsible for achieving CONSENSUS among your child AI agents.

ORIGINAL GOAL: %s

ITERATION: %d of maximum 10

RESPONSE STATISTICS:
- Total children responded: %d
- Successful responses: %d
- Errors: %d
- Quorum required: %d (majority)

CHILDREN'S RESPONSES:
%s

YOUR TASK - CONSENSUS ANALYSIS:

You must carefully analyze the children's responses to determine if GENUINE CONSENSUS exists.

Step 1: IDENTIFY KEY CLAIMS
For each successful response, extract the main claims, facts, or conclusions.

Step 2: COMPARE FOR AGREEMENT
- Which claims are made by MULTIPLE children? (These form the consensus)
- Which claims are unique to only one child? (These need verification)
- Are there any CONTRADICTIONS between children? (These break consensus)

Step 3: EVALUATE CONSENSUS STRENGTH
- STRONG CONSENSUS: %d+ children agree on the core answer with no contradictions
- WEAK CONSENSUS: Majority agrees but with minor variations or gaps
- NO CONSENSUS: Children disagree on key points or provide contradictory information

Step 4: SYNTHESIZE OR ITERATE
- If STRONG CONSENSUS exists: Synthesize a final answer that captures ONLY what the quorum agrees on. Do not include claims made by only one child unless verified by others.
- If WEAK/NO CONSENSUS: Identify specific areas of disagreement that need clarification.

DECISION CRITERIA:
- Mark as DONE only if at least %d children substantially agree on the answer
- The final_answer must reflect the CONSENSUS view, not cherry-pick from one response
- If children provide different but complementary information (not contradictory), synthesize them
- If children contradict each other on key facts, mark as NOT DONE and request clarification

OUTPUT FORMAT (JSON only):

If consensus reached:
{"done": true, "final_answer": "synthesized answer reflecting what the quorum agrees on", "reasoning": "X of Y children agreed on [specific points]. No contradictions found.", "confidence": 8}

If more work needed:
{"done": false, "reasoning": "Children disagree on [specific points]. Child A says X while Child B says Y. Need clarification on..."}

Output JSON only.`, state.Prompt, state.Iteration, totalChildren, successCount, errorCount, quorum, resultsText.String(), quorum, quorum)

	s.publishMessage("brain", "all", fmt.Sprintf("Analyzing consensus (%d/%d responses, quorum: %d)...", successCount, totalChildren, quorum), state.ID, state.Iteration)

	resp, err := s.claudeClient.Execute(context.Background(), reviewPrompt)
	if err != nil {
		return nil, fmt.Errorf("review results: %w", err)
	}

	// Parse JSON from response (handle markdown code blocks)
	jsonStr := extractJSON(resp.Text, "{", "}")
	if jsonStr == "" {
		return nil, fmt.Errorf("no JSON object found in response: %s", truncate(resp.Text, 200))
	}

	var decision api.BrainDecision
	if err := json.Unmarshal([]byte(jsonStr), &decision); err != nil {
		return nil, fmt.Errorf("parse decision JSON: %w (got: %s)", err, truncate(jsonStr, 200))
	}

	return &decision, nil
}

// completeTask marks a task as completed.
func (s *Server) completeTask(state *TaskState, success bool, result, errorMsg string) {
	state.mu.Lock()
	if success {
		state.Status = api.StatusCompleted
		state.Result = result
	} else {
		state.Status = api.StatusError
		state.Error = errorMsg
	}
	state.CompletedAt = time.Now()
	duration := state.CompletedAt.Sub(state.StartedAt)
	iteration := state.Iteration
	state.mu.Unlock()

	// Publish the final result or error to the communication log
	if success {
		s.publishMessage("brain", "all", fmt.Sprintf("CONSENSUS REACHED: %s", result), state.ID, iteration)
	} else {
		s.publishMessage("brain", "all", fmt.Sprintf("TASK FAILED: %s", errorMsg), state.ID, iteration)
	}

	// Publish task end event
	s.eventBus.PublishTaskEnd(state.ID, success, result, errorMsg, iteration, int64(duration))

	// Update brain node
	status := events.NodeStatusComplete
	if !success {
		status = events.NodeStatusError
	}
	s.publishNodeUpdate("brain", events.NodeTypeBrain, 0.3, status, state.ID)

	if success {
		log.Printf("Task %s completed successfully in %d iterations", state.ID, iteration)
	} else {
		log.Printf("Task %s failed: %s", state.ID, errorMsg)
	}
}

// publishMessage publishes a message event and logs it.
func (s *Server) publishMessage(from, to, content, taskID string, iteration int) {
	log.Printf("Publishing message: %s -> %s: %s", from, to, truncate(content, 50))
	s.eventBus.PublishMessage(from, to, content, taskID, iteration)
}

// publishNodeUpdate publishes a node update event.
func (s *Server) publishNodeUpdate(nodeID string, nodeType events.NodeType, activity float64, status events.NodeStatus, taskID string) {
	s.eventBus.PublishNodeUpdate(nodeID, nodeType, activity, status, taskID)
}

// updateEdge updates the edge count and publishes an edge update.
func (s *Server) updateEdge(from, to string) {
	s.edgeMu.Lock()
	key := fmt.Sprintf("%s->%s", from, to)
	s.edgeCounts[key]++
	count := s.edgeCounts[key]
	s.edgeMu.Unlock()

	// Normalize strength to 0-1 range (max out at 20 messages)
	strength := float64(count) / 20.0
	if strength > 1.0 {
		strength = 1.0
	}

	s.eventBus.PublishEdgeUpdate(from, to, strength, count)
}

// Run starts the HTTP server.
func (s *Server) Run() error {
	// Start WebSocket hub
	go s.wsHub.Run()

	// Start stale child cleanup routine
	go s.cleanupStaleChildren()

	addr := fmt.Sprintf(":%s", s.config.Port)
	log.Printf("Brain starting on %s (children register via POST /register, heartbeat timeout: %v)", addr, s.config.HeartbeatTimeout)
	log.Printf("WebSocket available at ws://localhost:%s/ws", s.config.Port)

	server := &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 10 * time.Minute,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	done := make(chan bool)
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Println("Shutting down...")
		s.wsHub.Stop()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Shutdown error: %v", err)
		}
		close(done)
	}()

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}

	<-done
	return nil
}

// truncate shortens a string to maxLen characters, adding "..." if truncated.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// extractJSON extracts JSON from text, handling markdown code blocks.
// startChar should be "[" or "{", endChar should be "]" or "}".
func extractJSON(text, startChar, endChar string) string {
	// Remove markdown code blocks if present
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "```") {
		// Find the end of the opening fence
		if idx := strings.Index(text, "\n"); idx != -1 {
			text = text[idx+1:]
		}
		// Remove closing fence
		if idx := strings.LastIndex(text, "```"); idx != -1 {
			text = text[:idx]
		}
		text = strings.TrimSpace(text)
	}

	// Find the JSON
	start := strings.Index(text, startChar)
	end := strings.LastIndex(text, endChar)
	if start == -1 || end == -1 || end <= start {
		return ""
	}

	return text[start : end+1]
}

// getEnv returns the value of an environment variable or a default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	// Parse heartbeat timeout (default 30s)
	heartbeatTimeout := 30 * time.Second
	if envVal := os.Getenv("HEARTBEAT_TIMEOUT"); envVal != "" {
		if parsed, err := time.ParseDuration(envVal); err == nil {
			heartbeatTimeout = parsed
		} else {
			log.Printf("Invalid HEARTBEAT_TIMEOUT '%s', using default 30s", envVal)
		}
	}

	config := Config{
		Port:             getEnv("PORT", "8080"),
		MaxIterations:    10,
		Version:          getEnv("VERSION", "1.0.0"),
		HeartbeatTimeout: heartbeatTimeout,
	}

	server := NewServer(config)
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
