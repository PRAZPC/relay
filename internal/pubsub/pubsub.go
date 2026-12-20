package pubsub

import (
	"errors"
	"path"
	"sort"
	"sync"
)

const (
	maxSubscriptions = 1024
	MaxNameBytes     = 1024
	queueCapacity    = 128
	defaultByteLimit = 8 * 1024 * 1024
)

// Message contains one delivery to an exact or pattern subscription.
type Message struct {
	Channel string
	Content string
	ref     *subscription
	size    int
}

func (m Message) Pattern() (string, bool) { return m.ref.name, m.ref.pattern }

type subscription struct {
	name    string
	pattern bool
	owner   *Subscriber
}

type Subscriber struct {
	channels map[string]*subscription
	patterns map[string]*subscription
	queue    chan Message
	bytes    int
	limit    int
}

func NewSubscriber(limit int) *Subscriber {
	if limit <= 0 {
		limit = defaultByteLimit
	}
	return &Subscriber{
		channels: make(map[string]*subscription), patterns: make(map[string]*subscription),
		queue: make(chan Message, queueCapacity), limit: limit,
	}
}

// Count is safe to call from the connection that owns the subscriber.
func (s *Subscriber) Count() int { return len(s.channels) + len(s.patterns) }

func (s *Subscriber) Messages() <-chan Message { return s.queue }

// Ack describes a subscription change and the resulting total.
type Ack struct {
	Name  string
	Null  bool
	Count int
}

type Hub struct {
	mu       sync.Mutex
	channels map[string]map[*subscription]struct{}
	patterns map[string]map[*subscription]struct{}
}

func New() *Hub {
	return &Hub{
		channels: make(map[string]map[*subscription]struct{}),
		patterns: make(map[string]map[*subscription]struct{}),
	}
}

func (h *Hub) subscriptions(s *Subscriber, patterns bool) (map[string]*subscription, map[string]map[*subscription]struct{}) {
	if patterns {
		return s.patterns, h.patterns
	}
	return s.channels, h.channels
}

func (h *Hub) Subscribe(s *Subscriber, names []string, patterns bool) ([]Ack, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	owned, index := h.subscriptions(s, patterns)
	added := make(map[string]struct{}, len(names))
	for _, name := range names {
		if len(name) > MaxNameBytes {
			return nil, errors.New("subscription name exceeds 1024 bytes")
		}
		if patterns {
			if _, err := path.Match(name, ""); err != nil {
				return nil, errors.New("invalid subscription pattern")
			}
		}
		if owned[name] == nil {
			added[name] = struct{}{}
		}
	}
	if len(added)+s.Count() > maxSubscriptions {
		return nil, errors.New("too many subscriptions")
	}
	acks := make([]Ack, 0, len(names))
	for _, name := range names {
		if owned[name] == nil {
			ref := &subscription{name: name, pattern: patterns, owner: s}
			owned[name] = ref
			if index[name] == nil {
				index[name] = make(map[*subscription]struct{})
			}
			index[name][ref] = struct{}{}
		}
		acks = append(acks, Ack{Name: name, Count: s.Count()})
	}
	return acks, nil
}

func (h *Hub) Unsubscribe(s *Subscriber, names []string, patterns bool) []Ack {
	h.mu.Lock()
	defer h.mu.Unlock()
	owned, index := h.subscriptions(s, patterns)
	if len(names) == 0 {
		for name := range owned {
			names = append(names, name)
		}
		if len(names) == 0 {
			return []Ack{{Null: true, Count: s.Count()}}
		}
		sort.Strings(names)
	}
	acks := make([]Ack, 0, len(names))
	for _, name := range names {
		remove(owned, index, name)
		acks = append(acks, Ack{Name: name, Count: s.Count()})
	}
	if s.Count() == 0 {
		for len(s.queue) > 0 {
			<-s.queue
		}
		s.bytes = 0
	}
	return acks
}

func remove(owned map[string]*subscription, index map[string]map[*subscription]struct{}, name string) {
	delete(index[name], owned[name])
	if len(index[name]) == 0 {
		delete(index, name)
	}
	delete(owned, name)
}

func (h *Hub) Close(s *Subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for name := range s.channels {
		remove(s.channels, h.channels, name)
	}
	for name := range s.patterns {
		remove(s.patterns, h.patterns, name)
	}
}

// Publish queues a delivery for each matching subscription with available space.
func (h *Hub) Publish(channel, content string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	count := enqueue(h.channels[channel], channel, content)
	for pattern, refs := range h.patterns {
		if match, _ := path.Match(pattern, channel); match {
			count += enqueue(refs, channel, content)
		}
	}
	return count
}

func enqueue(refs map[*subscription]struct{}, channel, content string) int {
	count := 0
	for ref := range refs {
		// Include room for frame headers and the message type.
		size := len(channel) + len(content) + 64
		if ref.pattern {
			size += len(ref.name)
		}
		s := ref.owner
		if size > s.limit-s.bytes || len(s.queue) == cap(s.queue) {
			continue
		}
		s.queue <- Message{Channel: channel, Content: content, ref: ref, size: size}
		s.bytes += size
		count++
	}
	return count
}

// Consume releases queue space and checks whether the delivery is still subscribed.
func (h *Hub) Consume(s *Subscriber, message Message) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	s.bytes -= message.size
	owned, _ := h.subscriptions(s, message.ref.pattern)
	return owned[message.ref.name] == message.ref
}
