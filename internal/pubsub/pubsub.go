package pubsub

import (
	"sync"
)

// Message represents a published message.
type Message struct {
	Channel string
	Content []byte
}

// Subscriber represents a connected subscriber.
type Subscriber struct {
	Channel       string
	Queue         chan []byte
	QueueBytes    uint64
	MaxQueueBytes uint64
}

// Hub manages Pub/Sub subscriptions and message delivery.
type Hub struct {
	mu sync.RWMutex

	// channel -> subscribers
	channels map[string]map[*Subscriber]struct{}
	// pattern -> subscriber -> bool
	patterns map[string]map[*Subscriber]struct{}

	// Metrics
	MessagesPublished uint64
	MessagesDelivered uint64
	MessagesDropped   uint64
}

// New creates a new Pub/Sub hub.
func New() *Hub {
	return &Hub{
		channels:      make(map[string]map[*Subscriber]struct{}),
		patterns:      make(map[string]map[*Subscriber]struct{}),
		MaxQueueBytes: 1024 * 1024, // 1 MB default
	}
}

// Subscribe adds a subscriber to a channel.
func (h *Hub) Subscribe(subscriber *Subscriber, channels []string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, ch := range channels {
		if h.channels[ch] == nil {
			h.channels[ch] = make(map[*Subscriber]struct{})
		}
		h.channels[ch][subscriber] = struct{}{}
	}

	return nil
}

// Unsubscribe removes a subscriber from channels.
func (h *Hub) Unsubscribe(subscriber *Subscriber, channels []string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, ch := range channels {
		if subs, exists := h.channels[ch]; exists {
			delete(subs, subscriber)
			if len(subs) == 0 {
				delete(h.channels, ch)
			}
		}
	}
}

// PSSubscribe adds a subscriber to pattern subscriptions.
func (h *Hub) PSSubscribe(subscriber *Subscriber, patterns []string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, p := range patterns {
		if h.patterns[p] == nil {
			h.patterns[p] = make(map[*Subscriber]struct{})
		}
		h.patterns[p][subscriber] = struct{}{}
	}

	return nil
}

// Publish sends a message to all subscribers of a channel.
func (h *Hub) Publish(channel string, content []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	msg := &Message{
		Channel: channel,
		Content: content,
	}
	h.MessagesPublished++

	delivered := 0

	// Get subscribers for this channel
	subscribers := h.channels[channel]

	// Check pattern subscribers
	for pattern, subs := range h.patterns {
		if matchesPattern(channel, pattern) {
			for sub := range subs {
				subscribers[sub] = struct{}{}
			}
		}
	}

	for sub := range subscribers {
		select {
		case sub.Queue <- []byte(content):
			sub.QueueBytes += uint64(len(content))
			h.MessagesDelivered++
			delivered++
		default:
			// Queue full, drop message
			sub.QueueBytes -= sub.MaxQueueBytes
			h.MessagesDropped++
		}
	}

	return delivered, nil
}

// matchesPattern checks if a channel matches a pattern.
func matchesPattern(channel, pattern string) bool {
	if pattern == "*" {
		return true
	}
	// Simple glob matching
	for i := 0; i < len(channel) && i < len(pattern); i++ {
		if pattern[i] == '*' {
			// Match any remaining characters
			return true
		}
		if channel[i] != pattern[i] {
			return false
		}
	}
	return channel == pattern
}

// Channels returns all active channels.
func (h *Hub) Channels() map[string]int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make(map[string]int)
	for ch, subs := range h.channels {
		result[ch] = len(subs)
	}
	return result
}

// NumSub returns subscriber counts for channels.
func (h *Hub) NumSub(channels []string) map[string]int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make(map[string]int)
	for _, ch := range channels {
		if subs, exists := h.channels[ch]; exists {
			result[ch] = len(subs)
		} else {
			result[ch] = 0
		}
	}
	return result
}

// GetMetrics returns current metrics.
func (h *Hub) GetMetrics() map[string]uint64 {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return map[string]uint64{
		"messages_published": h.MessagesPublished,
		"messages_delivered": h.MessagesDelivered,
		"messages_dropped":   h.MessagesDropped,
	}
}
