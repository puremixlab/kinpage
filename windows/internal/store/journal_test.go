package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"windows/internal/feeds"
)

func TestLibraryJournalReplaysUpdatesAndIgnoresAnInterruptedAppend(t *testing.T) {
	dir := t.TempDir()
	first, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	const address = "https://example.test/feed"
	if _, err := first.SaveSubscription(address, feeds.Feed{Title: "Feed", Items: []feeds.Item{{ID: "post", Content: strings.Repeat("body ", 4000)}}}); err != nil {
		t.Fatal(err)
	}
	checkpoint := filepath.Join(dir, "library.json")
	original, err := os.ReadFile(checkpoint)
	if err != nil {
		t.Fatal(err)
	}
	other, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.SetSubscriptionRead(address, "post", true); err != nil {
		t.Fatal(err)
	}
	if err := other.SetPreventSleep(true); !errors.Is(err, ErrLibraryChanged) {
		t.Fatalf("stale writer returned %v", err)
	}
	if changed, err := other.ReloadIfExternallyModified(); err != nil || !changed {
		t.Fatalf("reload changed=%v err=%v", changed, err)
	}
	if err := other.SetPreventSleep(true); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(checkpoint); err != nil || !bytes.Equal(got, original) {
		t.Fatal("an incremental write replaced the checkpoint")
	}
	journal := checkpoint + ".journal"
	persisted, err := os.ReadFile(journal)
	if err != nil || len(persisted) > 1024 {
		t.Fatalf("unexpected journal size %d: %v", len(persisted), err)
	}
	if err := os.WriteFile(journal, append(persisted, []byte(`{"revision":`)...), 0600); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	item, ok := reopened.SubscriptionItem(address, "post")
	if !ok || !item.Read || !reopened.PreventSleep() {
		t.Fatal("lost committed updates while replaying the interrupted journal")
	}
	if err := reopened.SetSubscriptionRead(address, "post", false); err != nil {
		t.Fatal(err)
	}
	reopened, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if item, ok := reopened.SubscriptionItem(address, "post"); !ok || item.Read {
		t.Fatal("write following journal recovery did not persist")
	}
}
