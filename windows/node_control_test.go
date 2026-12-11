package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"windows/internal/store"
)

func TestTurningOffNodePersistsAndPreventsAutomaticRestart(t *testing.T) {
	root := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, root)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	lib := &Library{}
	if err := lib.SetIPFSEnabled(false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := lib.ensureNode(true); err == nil || !strings.Contains(err.Error(), "已关闭") {
		t.Fatalf("automatic start was not blocked: %v", err)
	}
	reopened, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reopened.IPFSDisabled() {
		t.Fatal("stopped preference was not saved")
	}
	status, err := lib.IPFSStatus()
	if err != nil || !status.Disabled || status.Running {
		t.Fatalf("unexpected status: %+v %v", status, err)
	}
}

func TestIPFSStatusDoesNotFailBusyWhilePublicOperationRuns(t *testing.T) {
	root := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, root)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	lib := &Library{}
	lib.publicMu.Lock()
	defer lib.publicMu.Unlock()
	status, err := lib.IPFSStatus()
	if err != nil {
		t.Fatalf("IPFSStatus failed while publicMu held: %v", err)
	}
	if status.Running {
		t.Fatalf("expected non-running status: %+v", status)
	}
}

func TestNodeControlStartsStopsAndReopensOwnedKubo(t *testing.T) {
	if os.Getenv("PLANET_TEST_ONLINE") != "1" {
		t.Skip("online Kubo required")
	}
	exe := os.Getenv("PLANET_TEST_KUBO")
	if exe == "" {
		t.Skip("Kubo required")
	}
	root := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, root)
	mygo.App.SetPath(mygo.PathResources, filepath.Dir(exe))
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, ""); mygo.App.SetPath(mygo.PathResources, "") })
	lib := &Library{}
	starts := 0
	lib.ipfsStarted = func() {
		starts++
		if node := lib.getNode(); node == nil || !node.Alive() {
			t.Error("node was not ready when startup was reported")
		}
	}
	t.Cleanup(lib.closeNode)
	if err := lib.SetIPFSEnabled(true); err != nil {
		t.Fatal(err)
	}
	status, err := lib.IPFSStatus()
	if err != nil || !status.Running || !status.Online || status.Gateway == "" {
		t.Fatalf("started: %+v %v", status, err)
	}
	if err := lib.SetIPFSEnabled(false); err != nil {
		t.Fatal(err)
	}
	status, err = lib.IPFSStatus()
	if err != nil || status.Running || !status.Disabled {
		t.Fatalf("stopped: %+v %v", status, err)
	}
	if err := lib.SetIPFSEnabled(true); err != nil {
		t.Fatal(err)
	}
	status, err = lib.IPFSStatus()
	if err != nil || !status.Running || status.Disabled {
		t.Fatalf("restarted: %+v %v", status, err)
	}
	if starts != 2 {
		t.Fatalf("received %d startup notifications, want one for each start", starts)
	}
}

func TestScheduleKinpinConnectAsyncAndDedup(t *testing.T) {
	const peerID = "12D3KooWFDpahx2medRbWCMxxLmGDomiEj5mSmV1CjGjFXv9LKoa"
	started := make(chan string, 2)
	release := make(chan struct{})
	var calls atomic.Int32

	lib := &Library{
		kinpinConnect: func(ctx context.Context, addr string) error {
			calls.Add(1)
			started <- addr
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}

	// Scheduling must return immediately without waiting for the dial to finish.
	lib.scheduleKinpinConnect(nil, "https://pin.example", peerID)
	lib.scheduleKinpinConnect(nil, "https://pin.example", peerID)

	want := "/dns/pin.example/tcp/443/tls/sni/pin.example/ws/p2p/" + peerID
	select {
	case got := <-started:
		if got != want {
			t.Fatalf("dialed %q, want %q", got, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for async Kinpin connect")
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("concurrent duplicate dial count = %d, want 1", got)
	}

	// Shutdown cancels the in-flight worker cleanly.
	lib.stopProvideWorkers()

	// After the prior dial finishes, a new dial to the same address is allowed again.
	close(release)
	lib.scheduleKinpinConnect(nil, "https://pin.example", peerID)
	select {
	case got := <-started:
		if got != want {
			t.Fatalf("second dial = %q, want %q", got, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for second Kinpin connect")
	}
	lib.stopProvideWorkers()
	if got := calls.Load(); got != 2 {
		t.Fatalf("total dial count = %d, want 2", got)
	}
}
