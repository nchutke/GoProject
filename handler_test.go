package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"task-service/logger"
	"task-service/task"
	"task-service/tracer"
)

// TestListTasks verifies that the GET /tasks endpoint returns all tasks.
func TestListTasks(t *testing.T) {
	// Setup dependencies
	log := logger.NewLogger(logger.ErrorLevel) // only errors to keep test output clean
	tracer := tracer.NewTracer()
	storage := task.NewStorage()
	// Seed with known data
	_ = storage.Add(task.Task{ID: "a1", Title: "Test Task 1"})
	_ = storage.Add(task.Task{ID: "a2", Title: "Test Task 2"})

	handler := NewTaskHandler(storage, log, tracer)

	req := httptest.NewRequest("GET", "/tasks", nil)
	w := httptest.NewRecorder()

	handler.ListTasks(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status OK, got %v", resp.StatusCode)
	}

	var tasks []task.Task
	if err := json.NewDecoder(resp.Body).Decode(&tasks); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(tasks))
	}
}

// TestCreateTask tests creating a new task.
func TestCreateTask(t *testing.T) {
	log := logger.NewLogger(logger.ErrorLevel)
	tracer := tracer.NewTracer()
	storage := task.NewStorage()
	handler := NewTaskHandler(storage, log, tracer)

	newTask := task.Task{ID: "new", Title: "Buy milk"}
	body, _ := json.Marshal(newTask)
	req := httptest.NewRequest("POST", "/tasks", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateTask(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected status Created, got %v", resp.StatusCode)
	}

	var created task.Task
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if created.ID != newTask.ID || created.Title != newTask.Title {
		t.Errorf("returned task does not match: got %+v, want %+v", created, newTask)
	}
}