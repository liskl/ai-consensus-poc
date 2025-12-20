// Package main implements the child agent service for the consensus system.
// Each child service receives tasks from the brain, executes them using Claude Code,
// and reports results back.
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
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/liskl/ai-consensus-poc/internal/api"
	"github.com/liskl/ai-consensus-poc/internal/claude"
)

// Config holds the child service configuration.
type Config struct {
	// ChildID is the unique identifier for this child instance (pod hostname for display).
	ChildID string
	// PodIP is the pod's IP address for registration URL.
	PodIP string
	// BrainURL is the URL of the brain service.
	BrainURL string
	// Port is the port to listen on.
	Port string
	// Version is the service version.
	Version string
	// HeartbeatInterval is how often to send heartbeats to brain (default 10s).
	HeartbeatInterval time.Duration
}

// Server is the child agent HTTP server.
type Server struct {
	config       Config
	claudeClient claude.Executor
	httpClient   *http.Client
	router       chi.Router
}

// NewServer creates a new child server.
func NewServer(config Config) *Server {
	s := &Server{
		config:       config,
		claudeClient: claude.NewClient().WithTimeout(5 * time.Minute),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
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

	// Routes
	r.Get("/health", s.handleHealth)
	r.Post("/execute", s.handleExecute)

	s.router = r
}

// handleHealth returns the health status of the child service.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	resp := api.HealthResponse{
		Status:  "ok",
		Service: fmt.Sprintf("child-%s", s.config.ChildID),
		Version: s.config.Version,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleExecute receives a task from the brain and executes it.
func (s *Server) handleExecute(w http.ResponseWriter, r *http.Request) {
	var req api.ExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("[%s] Received task: %s (iteration %d)", s.config.ChildID, req.SubtaskID, req.Iteration)

	// Acknowledge receipt
	resp := api.ExecuteResponse{
		TaskID:    req.TaskID,
		SubtaskID: req.SubtaskID,
		Status:    "accepted",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

	// Execute the task asynchronously
	go s.executeTask(req)
}

// executeTask runs the task using Claude Code and reports the result.
func (s *Server) executeTask(req api.ExecuteRequest) {
	start := time.Now()

	modelInfo := ""
	if req.Model != "" {
		modelInfo = fmt.Sprintf(" (model: %s)", req.Model)
	}
	log.Printf("[%s] Executing%s: %s", s.config.ChildID, modelInfo, truncate(req.Instruction, 100))

	// Execute using Claude Code with the specified model
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	response, err := s.claudeClient.ExecuteWithModel(ctx, req.Instruction, req.Model)

	result := api.ChildResult{
		ChildID:     s.config.ChildID,
		TaskID:      req.TaskID,
		SubtaskID:   req.SubtaskID,
		Duration:    time.Since(start),
		CompletedAt: time.Now(),
	}

	if err != nil {
		result.Error = err.Error()
		log.Printf("[%s] Task %s failed: %v", s.config.ChildID, req.SubtaskID, err)
	} else {
		result.Response = response.Text
		log.Printf("[%s] Task %s completed in %v", s.config.ChildID, req.SubtaskID, result.Duration)
	}

	// Report result to brain
	if err := s.reportResult(result); err != nil {
		log.Printf("[%s] Failed to report result: %v", s.config.ChildID, err)
	}
}

// reportResult sends the task result back to the brain service.
func (s *Server) reportResult(result api.ChildResult) error {
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}

	url := fmt.Sprintf("%s/result", s.config.BrainURL)
	resp, err := s.httpClient.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("post result: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("brain returned status %d", resp.StatusCode)
	}

	return nil
}

// registerWithBrain registers this child with the brain service.
func (s *Server) registerWithBrain() error {
	// Use the pod IP for direct communication
	selfURL := fmt.Sprintf("http://%s:%s", s.config.PodIP, s.config.Port)

	req := api.RegisterRequest{
		ChildID: s.config.ChildID, // Pod hostname for unique display name
		URL:     selfURL,
	}

	data, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshal register request: %w", err)
	}

	url := fmt.Sprintf("%s/register", s.config.BrainURL)
	resp, err := s.httpClient.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("register with brain: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("brain returned status %d", resp.StatusCode)
	}

	log.Printf("[%s] Registered with brain at %s", s.config.ChildID, s.config.BrainURL)
	return nil
}

// sendHeartbeat sends a heartbeat to the brain service.
func (s *Server) sendHeartbeat() error {
	data, err := json.Marshal(map[string]string{"child_id": s.config.ChildID})
	if err != nil {
		return fmt.Errorf("marshal heartbeat: %w", err)
	}

	url := fmt.Sprintf("%s/heartbeat", s.config.BrainURL)
	resp, err := s.httpClient.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("send heartbeat: %w", err)
	}
	defer resp.Body.Close()

	// If we get a 404, we need to re-register
	if resp.StatusCode == http.StatusNotFound {
		log.Printf("[%s] Not registered with brain, re-registering...", s.config.ChildID)
		return s.registerWithBrain()
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("brain returned status %d", resp.StatusCode)
	}

	return nil
}

// heartbeatLoop sends periodic heartbeats to the brain.
func (s *Server) heartbeatLoop(ctx context.Context) {
	ticker := time.NewTicker(s.config.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.sendHeartbeat(); err != nil {
				log.Printf("[%s] Heartbeat failed: %v", s.config.ChildID, err)
			}
		}
	}
}

// Run starts the HTTP server.
func (s *Server) Run() error {
	addr := fmt.Sprintf(":%s", s.config.Port)
	log.Printf("Child %s (ip: %s) starting on %s (brain: %s, heartbeat: %v)", s.config.ChildID, s.config.PodIP, addr, s.config.BrainURL, s.config.HeartbeatInterval)

	server := &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 10 * time.Minute,
		IdleTimeout:  60 * time.Second,
	}

	// Context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())

	// Register with brain (retry a few times on startup)
	go func() {
		for i := 0; i < 10; i++ {
			if err := s.registerWithBrain(); err != nil {
				log.Printf("[%s] Registration attempt %d failed: %v", s.config.ChildID, i+1, err)
				time.Sleep(2 * time.Second)
				continue
			}
			// Start heartbeat loop after successful registration
			go s.heartbeatLoop(ctx)
			return
		}
		log.Printf("[%s] Failed to register with brain after 10 attempts", s.config.ChildID)
	}()

	// Graceful shutdown
	done := make(chan bool)
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Println("Shutting down...")
		cancel() // Stop heartbeat loop

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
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

// getEnv returns the value of an environment variable or a default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	// Parse heartbeat interval (default 10s)
	heartbeatInterval := 10 * time.Second
	if envVal := os.Getenv("HEARTBEAT_INTERVAL"); envVal != "" {
		if parsed, err := time.ParseDuration(envVal); err == nil {
			heartbeatInterval = parsed
		} else {
			log.Printf("Invalid HEARTBEAT_INTERVAL '%s', using default 10s", envVal)
		}
	}

	// Get pod hostname for unique display name in UI
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	// POD_IP is set via Kubernetes downward API for registration URL
	podIP := getEnv("POD_IP", "127.0.0.1")

	config := Config{
		ChildID:           hostname,
		PodIP:             podIP,
		BrainURL:          getEnv("BRAIN_URL", "http://localhost:8080"),
		Port:              getEnv("PORT", "8081"),
		Version:           getEnv("VERSION", "1.0.0"),
		HeartbeatInterval: heartbeatInterval,
	}

	server := NewServer(config)
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
