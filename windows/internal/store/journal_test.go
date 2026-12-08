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

func TestJournalRejectsAnUnrelatedCheckpointAtTheSameRevision(t *testing.T) {
	const address = "https://example.test/feed"
	seed := func(id string) *Store {
		t.Helper()
		db, err := Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.SaveSubscription(address, feeds.Feed{Items: []feeds.Item{{ID: id, Title: id}}}); err != nil {
			t.Fatal(err)
		}
		return db
	}
	db, restored := seed("original"), seed("different")
	if err := db.SetSubscriptionRead(address, "original", true); err != nil {
		t.Fatal(err)
	}
	base, err := os.ReadFile(restored.path)
	if err != nil {
		t.Fatal(err)
	}
	journalPath := db.path + ".journal"
	log, err := os.ReadFile(journalPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(db.path, base, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(db.Directory()); err == nil || !strings.Contains(err.Error(), "资料库快照与日志不匹配") {
		t.Fatalf("wrong snapshot replay result: %v", err)
	}
	if after, err := os.ReadFile(journalPath); err != nil || !bytes.Equal(after, log) {
		t.Fatalf("wrong snapshot displaced its original log: %v", err)
	}
}

func TestJournalRecoversBeforeAMarkerAndChecksCommittedData(t *testing.T) {
	db := seedJournalSite(t)
	if err := db.SetPreventSleep(true); err != nil {
		t.Fatal(err)
	}
	path := db.path + ".journal"
	committed, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A large torn pending record can have its final newline intact. The
	// separate commit marker is written only after the record was flushed.
	pending := append(bytes.Repeat([]byte{0}, 8192), '\n')
	pending = append(pending, 0) // The marker's byte did not reach the file.
	if err := os.WriteFile(path, append(bytes.Clone(committed), pending...), 0600); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(db.Directory())
	if err != nil {
		t.Fatal(err)
	}
	if !reopened.PreventSleep() || reopened.disk.journalOffset != int64(len(committed)) {
		t.Fatal("recovery changed the committed state or consumed the pending tail")
	}
	if err := reopened.SetPreventSleep(false); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(db.Directory()); err != nil {
		t.Fatalf("journal after truncating the pending tail: %v", err)
	}

	corrupt := bytes.Replace(committed, []byte("true"), []byte("false"), 1)
	if bytes.Equal(committed, corrupt) {
		t.Fatal("fixture did not change the committed payload")
	}
	if err := os.WriteFile(path, corrupt, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(db.Directory()); err == nil || !strings.Contains(err.Error(), "已提交记录校验失败") {
		t.Fatalf("damaged committed update was not detected: %v", err)
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, corrupt) {
		t.Fatalf("opening changed the damaged log: %v", err)
	}
}

func TestCheckpointRecognizesTheJournalItAlreadyCompacted(t *testing.T) {
	db := seedJournalSite(t)
	if err := db.SetPreventSleep(true); err != nil {
		t.Fatal(err)
	}
	path := db.path + ".journal"
	oldLog, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	next := db.data
	next.CompactedJournal = libraryFileHash(oldLog)
	// Simulate replacement of the checkpoint followed by an interruption
	// before the old journal can be removed.
	if _, err := db.writeCheckpoint(next); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(db.Directory())
	if err != nil {
		t.Fatal(err)
	}
	if !reopened.PreventSleep() || reopened.disk.journalOffset != 0 {
		t.Fatal("the covered log was not recognized")
	}
	// A different edit on the same old checkpoint at the same revision must
	// not be mistaken for the exact log that was compacted.
	alternate, err := encodeJournalRecord(db.disk.checkpointHash, libraryUpdate{Revision: next.JournalRevision})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(alternate, "\n"+journalCommit...), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(db.Directory()); err == nil || !strings.Contains(err.Error(), "资料库快照与日志不匹配") {
		t.Fatalf("a different log was mistaken for the covered log: %v", err)
	}
	if err := os.WriteFile(path, oldLog, 0600); err != nil {
		t.Fatal(err)
	}
	reopened, err = Open(db.Directory())
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.SetPreventSleep(false); err != nil {
		t.Fatal(err)
	}
	again, err := Open(db.Directory())
	if err != nil {
		t.Fatal(err)
	}
	if again.PreventSleep() {
		t.Fatal("the new journal was not replayed")
	}
}

func TestJournalRollbackRefreshesTheStampForRetries(t *testing.T) {
	db := seedJournalSite(t)
	file, err := os.OpenFile(db.path+".journal", os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("{"); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := db.rollbackJournalAppend(file, db.disk.journalOffset); err != nil {
		t.Fatal(err)
	}
	if err := db.SetPreventSleep(true); err != nil {
		t.Fatalf("retry after restoring the original journal length: %v", err)
	}
}

func TestJournalPreservesAnUnboundDevelopmentLog(t *testing.T) {
	db := seedJournalSite(t)
	path := db.path + ".journal"
	legacy := []byte("{\"revision\":2}\n")
	if err := os.WriteFile(path, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(db.Directory()); err == nil || !strings.Contains(err.Error(), "旧版开发日志缺少快照校验") {
		t.Fatalf("unbound log was not rejected: %v", err)
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, legacy) {
		t.Fatalf("unbound log changed: %v", err)
	}
}

func seedJournalSite(t *testing.T) *Store {
	t.Helper()
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateSite("Site", ""); err != nil {
		t.Fatal(err)
	}
	return db
}
