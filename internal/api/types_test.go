package api

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTaskRequestJSON(t *testing.T) {
	req := TaskRequest{
		Prompt: "Build a REST API for user management",
	}

	// Marshal
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal TaskRequest: %v", err)
	}

	// Unmarshal
	var decoded TaskRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal TaskRequest: %v", err)
	}

	if decoded.Prompt != req.Prompt {
		t.Errorf("Prompt mismatch: got %q, want %q", decoded.Prompt, req.Prompt)
	}
}

func TestTaskResponseJSON(t *testing.T) {
	resp := TaskResponse{
		TaskID: "abc-123",
		Status: StatusStarted,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Failed to marshal TaskResponse: %v", err)
	}

	var decoded TaskResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal TaskResponse: %v", err)
	}

	if decoded.TaskID != resp.TaskID {
		t.Errorf("TaskID mismatch: got %q, want %q", decoded.TaskID, resp.TaskID)
	}
	if decoded.Status != resp.Status {
		t.Errorf("Status mismatch: got %q, want %q", decoded.Status, resp.Status)
	}
}

func TestExecuteRequestJSON(t *testing.T) {
	req := ExecuteRequest{
		TaskID:      "task-123",
		SubtaskID:   "subtask-1",
		Instruction: "Design the API endpoint structure",
		Iteration:   1,
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal ExecuteRequest: %v", err)
	}

	var decoded ExecuteRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal ExecuteRequest: %v", err)
	}

	if decoded.TaskID != req.TaskID {
		t.Errorf("TaskID mismatch: got %q, want %q", decoded.TaskID, req.TaskID)
	}
	if decoded.SubtaskID != req.SubtaskID {
		t.Errorf("SubtaskID mismatch: got %q, want %q", decoded.SubtaskID, req.SubtaskID)
	}
	if decoded.Instruction != req.Instruction {
		t.Errorf("Instruction mismatch: got %q, want %q", decoded.Instruction, req.Instruction)
	}
	if decoded.Iteration != req.Iteration {
		t.Errorf("Iteration mismatch: got %d, want %d", decoded.Iteration, req.Iteration)
	}
}

func TestChildResultJSON(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	result := ChildResult{
		ChildID:     "child-1",
		TaskID:      "task-123",
		SubtaskID:   "subtask-1",
		Response:    "Here is the endpoint structure: /api/v1/users...",
		Duration:    5 * time.Second,
		CompletedAt: now,
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal ChildResult: %v", err)
	}

	var decoded ChildResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal ChildResult: %v", err)
	}

	if decoded.ChildID != result.ChildID {
		t.Errorf("ChildID mismatch: got %q, want %q", decoded.ChildID, result.ChildID)
	}
	if decoded.Response != result.Response {
		t.Errorf("Response mismatch: got %q, want %q", decoded.Response, result.Response)
	}
}

func TestChildResultWithError(t *testing.T) {
	result := ChildResult{
		ChildID:   "child-2",
		TaskID:    "task-123",
		SubtaskID: "subtask-2",
		Error:     "Claude Code CLI not found",
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal ChildResult with error: %v", err)
	}

	// Verify error field is present in JSON
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Failed to unmarshal to map: %v", err)
	}

	if _, ok := raw["error"]; !ok {
		t.Error("Expected error field to be present in JSON")
	}
}

func TestBrainDecisionDone(t *testing.T) {
	decision := BrainDecision{
		Done:        true,
		FinalAnswer: "The API is complete. Here is the full implementation...",
		Reasoning:   "All children converged on the same design pattern.",
		Confidence:  9,
	}

	data, err := json.Marshal(decision)
	if err != nil {
		t.Fatalf("Failed to marshal BrainDecision: %v", err)
	}

	var decoded BrainDecision
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal BrainDecision: %v", err)
	}

	if !decoded.Done {
		t.Error("Expected Done to be true")
	}
	if decoded.FinalAnswer != decision.FinalAnswer {
		t.Errorf("FinalAnswer mismatch")
	}
	if decoded.Confidence != 9 {
		t.Errorf("Confidence mismatch: got %d, want 9", decoded.Confidence)
	}
}

func TestBrainDecisionContinue(t *testing.T) {
	decision := BrainDecision{
		Done: false,
		NextTasks: []ExecuteRequest{
			{TaskID: "task-123", SubtaskID: "subtask-3", Instruction: "Add error handling", Iteration: 2},
			{TaskID: "task-123", SubtaskID: "subtask-4", Instruction: "Write tests", Iteration: 2},
		},
		Reasoning: "Children diverged on error handling approach. Need refinement.",
	}

	data, err := json.Marshal(decision)
	if err != nil {
		t.Fatalf("Failed to marshal BrainDecision: %v", err)
	}

	var decoded BrainDecision
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal BrainDecision: %v", err)
	}

	if decoded.Done {
		t.Error("Expected Done to be false")
	}
	if len(decoded.NextTasks) != 2 {
		t.Errorf("NextTasks length mismatch: got %d, want 2", len(decoded.NextTasks))
	}
}

func TestHealthResponseJSON(t *testing.T) {
	resp := HealthResponse{
		Status:  "ok",
		Service: "child-1",
		Version: "1.0.0",
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Failed to marshal HealthResponse: %v", err)
	}

	var decoded HealthResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal HealthResponse: %v", err)
	}

	if decoded.Status != "ok" {
		t.Errorf("Status mismatch: got %q, want %q", decoded.Status, "ok")
	}
}

func TestStatusConstants(t *testing.T) {
	// Verify status constants are defined
	statuses := []string{StatusPending, StatusStarted, StatusProcessing, StatusCompleted, StatusError}
	expected := []string{"pending", "started", "processing", "completed", "error"}

	for i, status := range statuses {
		if status != expected[i] {
			t.Errorf("Status constant mismatch: got %q, want %q", status, expected[i])
		}
	}
}

func TestTaskStatusResponseOmitEmpty(t *testing.T) {
	// Test that optional fields are omitted when empty
	resp := TaskStatusResponse{
		TaskID:    "task-123",
		Status:    StatusProcessing,
		Iteration: 2,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Failed to marshal TaskStatusResponse: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Failed to unmarshal to map: %v", err)
	}

	// Result should be omitted when empty
	if _, ok := raw["result"]; ok {
		t.Error("Expected result field to be omitted when empty")
	}

	// Error should be omitted when empty
	if _, ok := raw["error"]; ok {
		t.Error("Expected error field to be omitted when empty")
	}
}
