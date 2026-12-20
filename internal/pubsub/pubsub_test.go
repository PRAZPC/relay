package pubsub

import (
	"strings"
	"testing"
)

func TestPublishBoundsSlowSubscriberByBytesAndFrames(t *testing.T) {
	hub := New()
	slow, fast := NewSubscriber(256), NewSubscriber(0)
	for _, sub := range []*Subscriber{slow, fast} {
		if _, err := hub.Subscribe(sub, []string{"events"}, false); err != nil {
			t.Fatal(err)
		}
	}
	content := strings.Repeat("x", 128)
	if got := hub.Publish("events", content); got != 2 {
		t.Fatalf("first publish accepted %d deliveries", got)
	}
	for i := 1; i < queueCapacity; i++ {
		if got := hub.Publish("events", content); got != 1 {
			t.Fatalf("publish %d accepted %d deliveries after slow subscriber reached its byte limit", i, got)
		}
	}
	if got := hub.Publish("events", content); got != 0 {
		t.Fatalf("publish accepted %d deliveries to full queues", got)
	}
	if !hub.Consume(slow, <-slow.Messages()) {
		t.Fatal("active subscriber lost its delivery")
	}
	if got := hub.Publish("events", content); got != 1 {
		t.Fatalf("publish accepted %d after freeing queue bytes", got)
	}
}

func TestSubscriptionChangesAreValidatedAndInvalidateQueuedMessages(t *testing.T) {
	hub := New()
	sub := NewSubscriber(0)
	if _, err := hub.Subscribe(sub, []string{"event*", "bad["}, true); err == nil || sub.Count() != 0 {
		t.Fatalf("invalid subscription changed state, count %d, error %v", sub.Count(), err)
	}
	if _, err := hub.Subscribe(sub, []string{"event*", "other*"}, true); err != nil {
		t.Fatal(err)
	}
	if got := hub.Publish("event1", "data"); got != 1 {
		t.Fatalf("pattern-only publish accepted %d deliveries", got)
	}
	hub.Unsubscribe(sub, []string{"event*"}, true)
	if _, err := hub.Subscribe(sub, []string{"event*"}, true); err != nil {
		t.Fatal(err)
	}
	if hub.Consume(sub, <-sub.Messages()) {
		t.Fatal("resubscription re-enabled a delivery from the previous subscription")
	}
	hub.Close(sub)
	if got := hub.Publish("event1", "data"); got != 0 {
		t.Fatalf("publish accepted %d deliveries after disconnect", got)
	}
}
