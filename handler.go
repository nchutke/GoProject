// Package main contains the HTTP handlers for the task service.
package main

import (
	"encoding/json"
	"net/http"
	"task-service/task"
	"task-service/tracer"
)

// TaskHandler wraps the storage, logger, and tracer for handling task requests.
type TaskHandler struct {
	storage *task.Storage
	logger  *Logger
	tracer  *tracer.Tracer
}

// NewTaskHandler creates a new handler instance.
func NewTaskHandler(storage *task.Storage, logger *Logger, tracer *tracer.Tracer) *TaskHandler {
	return &TaskHandler{
		storage: storage,
		logger:  logger,
		tracer:  tracer,
	}
}

// handleError sends a JSON error response and logs the error.
func (h *TaskHandler) handleError(w http.ResponseWriter, status int, message string, err error) {
	h.logger.Error("request failed: %s (error: %v)", message, err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// ListTasks returns all tasks.
func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	// Start a span for this operation
	ctx, span := h.tracer.StartSpan(r.Context(), "ListTasks", map[string]string{"method": r.Method})
	defer span.Finish()

	h.logger.Info("Listing all tasks")
	tasks := h.storage.GetAll()
	h.logger.Debug("Found %d tasks", len(tasks))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		h.handleError(w, http.StatusInternalServerError, "failed to encode tasks", err)
		return
	}
	// Log the span duration (in a real system you'd export it)
	h.logger.Debug("Span %s finished in %v", span.Name, span.EndTime.Sub(span.StartTime))
}

// CreateTask adds a new task.
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.StartSpan(r.Context(), "CreateTask", map[string]string{"method": r.Method})
	defer span.Finish()

	var t task.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		h.handleError(w, http.StatusBadRequest, "invalid JSON", err)
		return
	}
	// Basic validation
	if t.ID == "" || t.Title == "" {
		h.handleError(w, http.StatusBadRequest, "id and title are required", nil)
		return
	}

	h.logger.Info("Creating task with ID: %s", t.ID)
	if err := h.storage.Add(t); err != nil {
		h.handleError(w, http.StatusConflict, "task already exists", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(t)
	h.logger.Debug("Task created successfully")
}

// GetTask returns a single task by ID.
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.StartSpan(r.Context(), "GetTask", map[string]string{"method": r.Method})
	defer span.Finish()

	id := r.PathValue("id") // requires Go 1.22+ or gorilla/mux; using standard net/http with ServeMux
	if id == "" {
		h.handleError(w, http.StatusBadRequest, "missing id", nil)
		return
	}

	h.logger.Info("Fetching task: %s", id)
	t, err := h.storage.Get(id)
	if err != nil {
		h.handleError(w, http.StatusNotFound, "task not found", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(t)
}

// DeleteTask removes a task.
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.StartSpan(r.Context(), "DeleteTask", map[string]string{"method": r.Method})
	defer span.Finish()

	id := r.PathValue("id")
	if id == "" {
		h.handleError(w, http.StatusBadRequest, "missing id", nil)
		return
	}

	h.logger.Info("Deleting task: %s", id)
	if err := h.storage.Delete(id); err != nil {
		h.handleError(w, http.StatusNotFound, "task not found", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.logger.Debug("Task deleted")
}