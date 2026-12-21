package server

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/PRAZPC/relay/internal/cluster"
	"github.com/PRAZPC/relay/internal/config"
	"github.com/PRAZPC/relay/pkg/relayclient"
)

func TestClusterSlotOverridesRouteRequests(t *testing.T) {
	nodes := []string{"127.0.0.1:7000", "127.0.0.1:7001"}
	key := "{move}:key"
	slot := cluster.HashSlot(key)
	previous := int(slot) * len(nodes) / cluster.NumSlots
	owner := nodes[1-previous]
	overrides := map[uint16]string{slot: owner}
	dial := func(index int) *relayclient.Client {
		t.Helper()
		address := runFeatureServer(t, &config.Config{
			ListenAddr: "127.0.0.1:0", ClusterAddress: nodes[index], ClusterNodes: nodes, ClusterSlotOwners: overrides,
		})
		client, err := relayclient.NewClient(address)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		return client
	}
	old, newOwner := dial(previous), dial(1-previous)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if reply, err := old.Do(ctx, "CLUSTER", "KEYSLOT", key); err != nil || reply.Type != ':' || string(reply.Value) != strconv.Itoa(int(slot)) {
		t.Fatalf("key slot: %+v, %v", reply, err)
	}
	if err := old.Set(ctx, key, []byte("value")); err == nil || err.Error() != fmt.Sprintf("MOVED %d %s", slot, owner) {
		t.Fatalf("old owner redirect: %v", err)
	}
	if err := newOwner.Set(ctx, key, []byte("value")); err != nil {
		t.Fatal(err)
	}
	if reply, err := newOwner.Do(ctx, "MGET", key, "{move}:missing"); err != nil || len(reply.Array) != 2 || string(reply.Array[0].Value) != "value" {
		t.Fatalf("same-slot read: %+v, %v", reply, err)
	}
	reply, err := old.Do(ctx, "CLUSTER", "SLOTS")
	if err != nil || len(reply.Array)%3 != 0 {
		t.Fatalf("slot topology: %+v, %v", reply, err)
	}
	next := 0
	for i := 0; i < len(reply.Array); i += 3 {
		start, startErr := strconv.Atoi(string(reply.Array[i].Value))
		end, endErr := strconv.Atoi(string(reply.Array[i+1].Value))
		if startErr != nil || endErr != nil || start != next || end < start || end >= cluster.NumSlots {
			t.Fatalf("invalid range %d–%d after %d", start, end, next)
		}
		for position := start; position <= end; position++ {
			want := nodes[position*len(nodes)/cluster.NumSlots]
			if position == int(slot) {
				want = owner
			}
			if got := string(reply.Array[i+2].Value); got != want {
				t.Fatalf("slot %d owner = %q, want %q", position, got, want)
			}
		}
		next = end + 1
	}
	if next != cluster.NumSlots {
		t.Fatalf("topology omitted slots starting at %d", next)
	}
}
