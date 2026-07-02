// Package main is the entry point for the task microservice.
// It sets up routing, middleware, and starts the HTTP server.
package main

import (
	"net/http"
	"task-service/logger"
	"task-service/task"
	"task-service/tracer"
)

func main() {
	// Initialize dependencies
	log := logger.NewLogger(logger.InfoLevel) // logs at INFO and above
	tracer := tracer.NewTracer()
	storage := task.NewStorage()

	// Seed some initial data for demonstration
	_ = storage.Add(task.Task{ID: "1", Title: "Learn Go", Completed: false})
	_ = storage.Add(task.Task{ID: "2", Title: "Write microservice", Completed: true})

	handler := NewTaskHandler(storage, log, tracer)

	// Set up router
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", handler.ListTasks)
	mux.HandleFunc("POST /tasks", handler.CreateTask)
	mux.HandleFunc("GET /tasks/{id}", handler.GetTask)
	mux.HandleFunc("DELETE /tasks/{id}", handler.DeleteTask)

	// Middleware: log each request and start a root span (optional)
	wrappedMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log incoming request
		log.Info("Received %s %s", r.Method, r.URL.Path)
		// Start a root span for the whole request (we use per‑handler spans too)
		ctx, rootSpan := tracer.StartSpan(r.Context(), "HTTP "+r.Method+" "+r.URL.Path, map[string]string{
			"path":   r.URL.Path,
			"method": r.Method,
		})
		defer rootSpan.Finish()
		// Pass context (though not used in handlers currently, but shows how)
		r = r.WithContext(ctx)
		mux.ServeHTTP(w, r)
	})

	log.Info("Starting server on :8080")
	if err := http.ListenAndServe(":8080", wrappedMux); err != nil {
		log.Error("Server failed: %v", err)
	}
}