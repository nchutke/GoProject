// Package task provides the core data structures and storage for tasks.
package task

import (
	"errors"
	"sync"
	"time"
)

// Task represents a simple to‑do item.
type Task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"createdAt"`
}

// Storage holds all tasks in memory and protects access with a mutex.
type Storage struct {
	mu    sync.RWMutex
	items map[string]Task
}

// NewStorage creates a new empty storage.
func NewStorage() *Storage {
	return &Storage{
		items: make(map[string]Task),
	}
}

// Add inserts a new task. Returns an error if the ID already exists.
func (s *Storage) Add(t Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.items[t.ID]; exists {
		return errors.New("task already exists")
	}
	s.items[t.ID] = t
	return nil
}

// Get retrieves a task by ID. Returns an error if not found.
func (s *Storage) Get(id string) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.items[id]
	if !ok {
		return Task{}, errors.New("task not found")
	}
	return t, nil
}

// GetAll returns all tasks as a slice.
func (s *Storage) GetAll() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	all := make([]Task, 0, len(s.items))
	for _, t := range s.items {
		all = append(all, t)
	}
	return all
}

// Delete removes a task by ID. Returns an error if not found.
func (s *Storage) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.items[id]; !exists {
		return errors.New("task not found")
	}
	delete(s.items, id)
	return nil
}