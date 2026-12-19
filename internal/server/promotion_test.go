package server

import (
	"context"
	"testing"
	"time"

	"github.com/PRAZPC/relay/internal/config"
	"github.com/PRAZPC/relay/pkg/relayclient"
)

func TestManualReplicaPromotion(t *testing.T) {
	files := testTLSFiles(t)
	const password = "test-promotion"
	primary, cancelPrimary, primaryDone := startConfiguredTestServer(t, &config.Config{
		ListenAddr: "127.0.0.1:0", Role: "primary", TLS: files, Password: password,
	})
	t.Cleanup(cancelPrimary)
	replicaCfg := config.Config{
		ListenAddr: "127.0.0.1:0", Role: "replica", TLS: files, Password: password,
		DataDir: t.TempDir(), Persistence: config.PersistenceConfig{AOFEnabled: true},
		Replication: config.ReplicationConfig{
			PrimaryAddr: primary.Addr().String(), PrimaryCAFile: files.CertFile, HeartbeatMs: 20,
		},
	}
	replica, cancelReplica, replicaDone := startConfiguredTestServer(t, &replicaCfg)
	t.Cleanup(cancelReplica)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tlsConfig, err := relayclient.TLSWithCA(files.CertFile)
	if err != nil {
		t.Fatal(err)
	}
	dial := func(address string) *relayclient.Client {
		t.Helper()
		client, err := relayclient.Dial(ctx, address, relayclient.Options{TLSConfig: tlsConfig, Password: password})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		return client
	}
	writer, follower := dial(primary.Addr().String()), dial(replica.Addr().String())
	if _, err := writer.Do(ctx, "SET", "key", "value", "EX", "120"); err != nil {
		t.Fatal(err)
	}
	for {
		value, found, err := follower.Get(ctx, "key")
		if err == nil && found && string(value) == "value" {
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("replica did not catch up: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancelPrimary()
	if err := <-primaryDone; err != nil {
		t.Fatal(err)
	}
	if _, err := follower.Do(ctx, "REPLPREPARE"); err == nil {
		t.Fatal("preparation accepted without fencing acknowledgement")
	}
	if reply, err := follower.Do(ctx, "REPLPREPARE", "FENCED"); err != nil || string(reply.Value) != "OK" {
		t.Fatalf("prepare promotion: %+v, %v", reply, err)
	}
	if _, err := follower.Do(ctx, "REPLPREPARE", "FENCED"); err == nil {
		t.Fatal("preparation overwrote the existing AOF")
	}
	if err := follower.Set(ctx, "key", []byte("premature")); err == nil {
		t.Fatal("running replica became writable before restart")
	}
	cancelReplica()
	if err := <-replicaDone; err != nil {
		t.Fatal(err)
	}
	replicaCfg.Role = "primary"
	addr := runFeatureServer(t, &replicaCfg)
	promoted := dial(addr)
	if value, found, err := promoted.Get(ctx, "key"); err != nil || !found || string(value) != "value" {
		t.Fatalf("promoted primary read %q: %v", value, err)
	}
	if reply, err := promoted.Do(ctx, "PTTL", "key"); err != nil || reply.Type != ':' || string(reply.Value) == "-1" {
		t.Fatalf("promoted expiration: %+v, %v", reply, err)
	}
	if err := promoted.Set(ctx, "new", []byte("accepted")); err != nil {
		t.Fatal(err)
	}
}
