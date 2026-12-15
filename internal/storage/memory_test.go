package storage

import (
	"testing"
	"time"

	"github.com/relayproj/relay/internal/eviction"
)

func TestStringBudgetReclaimsExpiredKeysBeforeRejecting(t *testing.T) {
	db := New()
	now := time.Now()
	past := now.Add(-time.Second).UnixNano()
	value := Value{Type: TypeString, Data: "v"}
	db.Set("a", value)
	db.Set("b", value)
	db.SetExpiration("a", past)
	db.SetExpiration("b", past)
	db.Set("c", value)

	limit := uint64(3*entryOverhead + len("avcvdvalue"))
	if _, ok := db.PlanStringWrite("d", "value", limit, now, eviction.POLICY_NO_EVICTION); !ok {
		t.Fatal("write should fit after reclaiming one expired entry")
	}
	if db.data["a"] != nil && db.data["b"] != nil {
		t.Fatal("budget check did not reclaim an expired entry")
	}
	if db.data["a"] == nil && db.data["b"] == nil {
		t.Fatal("budget check reclaimed more entries than needed")
	}
	if db.data["c"] == nil {
		t.Fatal("budget check removed a live entry")
	}
	db.Set("d", Value{Type: TypeString, Data: "value"})
	db.ExpireKeys(now, 128)
	if want := uint64(2*entryOverhead + len("cvdvalue")); db.usedBytes != want {
		t.Fatalf("dataset bytes = %d, want %d", db.usedBytes, want)
	}
}
