package server

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PRAZPC/relay/internal/config"
	"github.com/PRAZPC/relay/pkg/relayclient"
)

func TestAutomaticFailover(t *testing.T) {
	files := testTLSFiles(t)
	const password = "test-failover"
	primary, cancelPrimary, primaryDone := startConfiguredTestServer(t, &config.Config{
		ListenAddr: "127.0.0.1:0", Role: "primary", TLS: files, Password: password,
	})
	t.Cleanup(cancelPrimary)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	attempt := filepath.Join(dir, "fence-attempt")
	permit := filepath.Join(dir, "allow-fence")
	replicaCfg := config.Config{
		ListenAddr: "127.0.0.1:0", Role: "replica", TLS: files, Password: password,
		DataDir: t.TempDir(), Persistence: config.PersistenceConfig{AOFEnabled: true},
		Replication: config.ReplicationConfig{
			PrimaryAddr: primary.Addr().String(), PrimaryCAFile: files.CertFile, HeartbeatMs: 20,
			FailoverAfterMs: 100,
			FenceCommand:    []string{executable, "-test.run=^TestFailoverFenceCommand$", "--", attempt, permit},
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
	waitFor := func(description string, check func() bool) {
		t.Helper()
		for !check() {
			select {
			case <-ctx.Done():
				t.Fatalf("timed out waiting for %s", description)
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	expectReadOnly := func(client *relayclient.Client) {
		t.Helper()
		if err := client.Set(ctx, "new", []byte("premature")); err == nil || !strings.Contains(err.Error(), "READONLY") {
			t.Fatalf("expected READONLY before promotion, got %v", err)
		}
	}
	writer, follower := dial(primary.Addr().String()), dial(replica.Addr().String())
	if _, err := writer.Do(ctx, "SET", "key", "value", "EX", "120"); err != nil {
		t.Fatal(err)
	}
	waitFor("initial replicated data", func() bool {
		value, found, err := follower.Get(ctx, "key")
		return err == nil && found && string(value) == "value"
	})
	expectReadOnly(follower)
	cancelPrimary()
	if err := <-primaryDone; err != nil {
		t.Fatal(err)
	}
	waitFor("fencing command attempt", func() bool {
		address, err := os.ReadFile(attempt)
		return err == nil && string(address) == replicaCfg.Replication.PrimaryAddr
	})
	expectReadOnly(follower)
	if err := os.WriteFile(permit, nil, 0600); err != nil {
		t.Fatal(err)
	}
	waitFor("writable promoted primary", func() bool {
		return follower.Set(ctx, "new", []byte("accepted")) == nil
	})
	status, err := follower.Do(ctx, "REPLSTATUS")
	if err != nil || len(status.Array) < 2 || string(status.Array[1].Value) != "primary" {
		t.Fatalf("promoted status: %+v, %v", status, err)
	}
	if reply, err := follower.Do(ctx, "PTTL", "key"); err != nil || reply.Type != ':' || string(reply.Value) == "-1" || string(reply.Value) == "-2" {
		t.Fatalf("promoted expiration: %+v, %v", reply, err)
	}
	downstreamCfg := config.Config{
		ListenAddr: "127.0.0.1:0", Role: "replica", TLS: files, Password: password,
		Replication: config.ReplicationConfig{
			PrimaryAddr: replica.Addr().String(), PrimaryCAFile: files.CertFile, HeartbeatMs: 20,
		},
	}
	downstream, stopDownstream, downstreamDone := startConfiguredTestServer(t, &downstreamCfg)
	t.Cleanup(stopDownstream)
	nextFollower := dial(downstream.Addr().String())
	waitFor("downstream replication from the promoted node", func() bool {
		value, found, err := nextFollower.Get(ctx, "new")
		return err == nil && found && string(value) == "accepted"
	})
	stopDownstream()
	if err := <-downstreamDone; err != nil {
		t.Fatal(err)
	}
	cancelReplica()
	if err := <-replicaDone; err != nil {
		t.Fatal(err)
	}
	restarted := dial(runFeatureServer(t, &replicaCfg))
	if value, found, err := restarted.Get(ctx, "new"); err != nil || !found || string(value) != "accepted" {
		t.Fatalf("restart lost acknowledged write: value %q, found %t, error %v", value, found, err)
	}
	if err := restarted.Set(ctx, "after-restart", []byte("writable")); err != nil {
		t.Fatal(err)
	}
}

func TestFailoverFenceCommand(t *testing.T) {
	for i, arg := range os.Args {
		if arg != "--" {
			continue
		}
		args := os.Args[i+1:]
		if len(args) != 3 {
			os.Exit(2)
		}
		_, permitted := os.Stat(args[1])
		if err := os.WriteFile(args[0], []byte(args[2]), 0600); err != nil || permitted != nil {
			os.Exit(1)
		}
		return
	}
}
