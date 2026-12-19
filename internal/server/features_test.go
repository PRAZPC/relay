package server

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/PRAZPC/relay/internal/cluster"
	"github.com/PRAZPC/relay/internal/config"
	"github.com/PRAZPC/relay/pkg/relayclient"
)

func runFeatureServer(t *testing.T, cfg *config.Config) string {
	t.Helper()
	srv, cancel, done := startConfiguredTestServer(t, cfg)
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	return srv.Addr().String()
}

func TestSDKAuthenticationTLSAndReplicaRefresh(t *testing.T) {
	tlsFiles := testTLSFiles(t)
	password := "testing credential"
	primaryAddr := runFeatureServer(t, &config.Config{
		ListenAddr: "127.0.0.1:0", Role: "primary", TLS: tlsFiles, Password: password,
		DataDir: t.TempDir(), Persistence: config.PersistenceConfig{AOFEnabled: true},
	})
	replicaAddr := runFeatureServer(t, &config.Config{
		ListenAddr: "127.0.0.1:0", Role: "replica", TLS: tlsFiles, Password: password,
		Replication: config.ReplicationConfig{PrimaryAddr: primaryAddr, PrimaryCAFile: tlsFiles.CertFile, HeartbeatMs: 25},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	clientTLS, err := relayclient.TLSWithCA(tlsFiles.CertFile)
	if err != nil {
		t.Fatal(err)
	}
	if conn, err := relayclient.Dial(ctx, primaryAddr, relayclient.Options{TLSConfig: clientTLS, Password: "wrong"}); err == nil {
		conn.Close()
		t.Fatal("primary accepted an incorrect password")
	}
	unauthenticated, err := relayclient.Dial(ctx, primaryAddr, relayclient.Options{TLSConfig: clientTLS})
	if err != nil {
		t.Fatal(err)
	}
	defer unauthenticated.Close()
	if _, _, err := unauthenticated.Get(ctx, "key"); err == nil || !strings.HasPrefix(err.Error(), "NOAUTH") {
		t.Fatalf("unauthenticated GET error = %v", err)
	}
	dial := func(addr string) *relayclient.Client {
		t.Helper()
		conn, err := relayclient.Dial(ctx, addr, relayclient.Options{TLSConfig: clientTLS, Password: password})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}
	primary, replica := dial(primaryAddr), dial(replicaAddr)
	if err := primary.Set(ctx, "key", []byte{0, 255}); err != nil {
		t.Fatal(err)
	}
	poll := func(found bool) {
		t.Helper()
		for ctx.Err() == nil {
			data, exists, err := replica.Get(ctx, "key")
			if err == nil && found == exists {
				if found && string(data) != "\x00\xff" {
					t.Fatalf("replica corrupted value: %q", data)
				}
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("replica did not converge to exists=%v", found)
	}
	poll(true)
	for {
		reply, err := replica.Do(ctx, "REPLSTATUS")
		if err != nil || len(reply.Array) != 12 {
			t.Fatalf("REPLSTATUS = %+v, %v", reply, err)
		}
		if string(reply.Array[3].Value) == "caught_up" && string(reply.Array[9].Value) == "0" &&
			string(reply.Array[5].Value) == string(reply.Array[7].Value) &&
			string(reply.Array[5].Value) != "-1" {
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("replica never reported a caught-up cursor: %+v", reply)
		}
		time.Sleep(10 * time.Millisecond)
	}
	var failure relayclient.CommandError
	if err := replica.Set(ctx, "key", []byte("forbidden")); !errors.As(err, &failure) ||
		!strings.HasPrefix(failure.Error(), "READONLY") {
		t.Fatalf("replica write error = %v", err)
	}
	if n, err := primary.Del(ctx, "key"); err != nil || n != 1 {
		t.Fatalf("DEL = %d, %v", n, err)
	}
	poll(false)
	if _, err := primary.Do(ctx, "COMPACT"); err != nil {
		t.Fatal(err)
	}
	if err := primary.Set(ctx, "key", []byte{0, 255}); err != nil {
		t.Fatal(err)
	}
	poll(true)
}

func testTLSFiles(t *testing.T) config.TLSConfig {
	t.Helper()
	pub, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
		KeyUsage:    x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	cert, err := x509.CreateCertificate(rand.Reader, template, template, pub, private)
	if err != nil {
		t.Fatal(err)
	}
	key, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	files := config.TLSConfig{CertFile: filepath.Join(dir, "cert.pem"), KeyFile: filepath.Join(dir, "key.pem")}
	if err := os.WriteFile(files.CertFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert}), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(files.KeyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}), 0600); err != nil {
		t.Fatal(err)
	}
	return files
}

func TestVectorSearchSurvivesCheckpoint(t *testing.T) {
	dir := t.TempDir()
	addr, kill := startPersistentProcess(t, dir)
	command := connectForCommand(t, addr)
	for _, args := range [][]string{
		{"VADD", "index", "z", "1", "0"}, {"VADD", "index", "a", "1", "0"}, {"VADD", "index", "b", "0", "1"},
	} {
		if reply := command(args...); reply.Type != ':' || string(reply.Value) != "1" {
			t.Fatalf("%v = %+v", args, reply)
		}
	}
	if reply := command("VADD", "index", "bad", "0", "0"); reply.Type != '-' {
		t.Fatalf("zero vector accepted: %+v", reply)
	}
	if reply := command("VADD", "index", "bad", "1"); reply.Type != '-' {
		t.Fatalf("dimension change accepted: %+v", reply)
	}
	if reply := command("COMPACT"); reply.Type != '+' {
		t.Fatalf("COMPACT = %+v", reply)
	}
	kill()
	addr, _ = startPersistentProcess(t, dir)
	command = connectForCommand(t, addr)
	got := command("VSEARCH", "index", "3", "1", "0")
	want := []string{"a", "1", "z", "1", "b", "0"}
	if len(got.Array) != len(want) {
		t.Fatalf("VSEARCH = %+v", got)
	}
	for i, field := range got.Array {
		if string(field.Value) != want[i] {
			t.Fatalf("VSEARCH element %d = %q, want %q", i, field.Value, want[i])
		}
	}
}

func TestStaticClusterRoutesCommands(t *testing.T) {
	nodes := []string{"first:7000", "second:7000"}
	firstAddr := runFeatureServer(t, &config.Config{
		ListenAddr: "127.0.0.1:0", ClusterNodes: nodes, ClusterAddress: nodes[0],
	})
	secondAddr := runFeatureServer(t, &config.Config{
		ListenAddr: "127.0.0.1:0", ClusterNodes: nodes, ClusterAddress: nodes[1],
	})
	first, second := connectForCommand(t, firstAddr), connectForCommand(t, secondAddr)
	var key string
	for i := 0; i < 1000; i++ {
		candidate := "key:" + strconv.Itoa(i)
		if cluster.HashSlot(candidate) >= cluster.NumSlots/2 {
			key = candidate
			break
		}
	}
	if key == "" {
		t.Fatal("unable to select a key for the second shard")
	}
	if reply := first("SET", key, "value"); reply.Type != '-' || !strings.HasSuffix(string(reply.Value), nodes[1]) {
		t.Fatalf("expected MOVED, got %+v", reply)
	}
	if reply := second("SET", key, "value"); reply.Type != '+' {
		t.Fatalf("owning shard rejected write: %+v", reply)
	}
	if reply := second("GET", key); string(reply.Value) != "value" {
		t.Fatalf("owning shard GET = %+v", reply)
	}
	if reply := second("MGET", key, key+"x"); reply.Type != '-' || !strings.HasPrefix(string(reply.Value), "CROSSSLOT") {
		t.Fatalf("expected CROSSSLOT, got %+v", reply)
	}
	if reply := first("CLUSTER", "slots"); len(reply.Array) != 6 {
		t.Fatalf("CLUSTER SLOTS = %+v", reply)
	}
}
