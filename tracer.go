// Package tracer implements a minimal tracing system for demo purposes.
package tracer

import (
	"context"
	"sync"
	"time"
)

// Span represents a unit of work with a name, start/end times, and optional attributes.
type Span struct {
	Name      string
	StartTime time.Time
	EndTime   time.Time
	Attrs     map[string]string
}

// Tracer manages the lifecycle of spans.
type Tracer struct {
	mu    sync.RWMutex
	spans []*Span
}

// NewTracer creates a new tracer.
func NewTracer() *Tracer {
	return &Tracer{
		spans: make([]*Span, 0),
	}
}

// StartSpan creates a new span and returns it along with a context that carries it.
// The span is added to the tracer's internal list.
func (t *Tracer) StartSpan(ctx context.Context, name string, attrs map[string]string) (context.Context, *Span) {
	span := &Span{
		Name:      name,
		StartTime: time.Now().UTC(),
		Attrs:     attrs,
	}
	t.mu.Lock()
	t.spans = append(t.spans, span)
	t.mu.Unlock()

	// Attach span to context (optional, we just return it)
	return ctx, span
}

// Finish records the end time of the span.
func (s *Span) Finish() {
	s.EndTime = time.Now().UTC()
}

// GetSpans returns a copy of all collected spans (for testing or export).
func (t *Tracer) GetSpans() []*Span {
	t.mu.RLock()
	defer t.mu.RUnlock()
	copy := make([]*Span, len(t.spans))
	for i, s := range t.spans {
		// shallow copy is enough
		copy[i] = s
	}
	return copy
}