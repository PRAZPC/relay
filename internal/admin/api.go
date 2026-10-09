// Package admin implements the HTTP admin API and SSE event stream.
package admin

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
)

// Metrics holds server metrics.
type Metrics struct {
	mu sync.RWMutex

	// Command metrics
	CommandsReceived   uint64
	CommandsCompleted  uint64
	CommandsFailed     uint64
	CommandLatencyP50  float64
	CommandLatencyP95  float64
	CommandLatencyP99  float64

	// Connection metrics
	Connections        uint64
	ActiveClients      uint64

	// Parser errors
	ParserErrors       uint64

	// Network metrics
	BytesReceived      uint64
	BytesSent          uint64
}

// Handler handles admin API requests.
type Handler struct {
	metrics *Metrics
}

// New creates a new admin handler.
func New(metrics *Metrics) *Handler {
	return &Handler{metrics: metrics}
}

// HealthHandler returns health check response.
func (h *Handler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "healthy",
		"role":   "standalone",
	})
}

// InfoHandler returns server info.
func (h *Handler) InfoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"version":      "1.0.0",
		"uptime":       "N/A",
		"role":         "standalone",
		"node_id":      "relay-1",
		"listen_addr":  "127.0.0.1:7000",
		"max_memory":   "512MB",
		"eviction_policy": "noeviction",
	})
}

// MetricsHandler returns metrics.
func (h *Handler) MetricsHandler(w http.ResponseWriter, r *http.Request) {
	h.metrics.mu.Lock()
	defer h.metrics.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"commands_received":  h.metrics.CommandsReceived,
		"commands_completed": h.metrics.CommandsCompleted,
		"commands_failed":    h.metrics.CommandsFailed,
		"connections":        h.metrics.Connections,
		"active_clients":     h.metrics.ActiveClients,
		"bytes_received":     h.metrics.BytesReceived,
		"bytes_sent":         h.metrics.BytesSent,
	})
}

// NewMetricsService creates a new metrics service.
func NewMetricsService() *Metrics {
	return &Metrics{
		CommandLatencyP50:  0.1,
		CommandLatencyP95:  0.5,
		CommandLatencyP99:  1.0,
	}
}

// RecordCommand records command execution metrics.
func (m *Metrics) RecordCommand(success bool, latency float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.CommandsReceived++
	if success {
		m.CommandsCompleted++
	} else {
		m.CommandsFailed++
	}
}

// Add to Metrics for SSE event handling
type Event struct {
	Type    string      `json:"type"`
	Timestamp int64     `json:"timestamp"`
	Data    interface{} `json:"data,omitempty"`
}

// EventBus handles SSE events.
type EventBus struct {
	mu    sync.RWMutex
	clients map[int]chan Event
	counter int
}

// NewEventBus creates a new event bus.
func NewEventBus() *EventBus {
	return &EventBus{
		clients: make(map[int]chan Event),
	}
}

// Subscribe adds a client to receive events.
func (b *EventBus) Subscribe() chan Event {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.counter++
	ch := make(chan Event, 100)
	b.clients[b.counter] = ch
	return ch
}

// Unsubscribe removes a client.
func (b *EventBus) Unsubscribe(id int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if ch, exists := b.clients[id]; exists {
		close(ch)
		delete(b.clients, id)
	}
}

// Publish sends an event to all clients.
func (b *EventBus) Publish(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, ch := range b.clients {
		select {
		case ch <- event:
		default:
			// Client channel is full, drop event
			slog.Warn("event channel full, dropping event")
		}
	}
}