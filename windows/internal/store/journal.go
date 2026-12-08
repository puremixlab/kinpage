package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"reflect"

	"windows/internal/feeds"
)

const journalLimit = 4 << 20

// A single byte after the record's newline marks a flushed record as committed.
const journalCommit = "\n"

var ErrLibraryChanged = errors.New("资料库已由另一个进程更新，请重试")

type fileStamp struct {
	exists bool
	size   int64
	mod    int64
}

type libraryStamp struct {
	checkpoint fileStamp
	journal    fileStamp
}

type libraryDisk struct {
	stamp             libraryStamp
	checkpointVersion int
	checkpointHash    string
	journalOffset     int64
	needsReload       bool
}

func statLibraryFile(path string) (fileStamp, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return fileStamp{}, nil
	}
	if err != nil {
		return fileStamp{}, err
	}
	if !info.Mode().IsRegular() {
		return fileStamp{}, fmt.Errorf("资料库文件类型无效: %s", path)
	}
	return fileStamp{exists: true, size: info.Size(), mod: info.ModTime().UnixNano()}, nil
}

func libraryFiles(path string) (libraryStamp, error) {
	checkpoint, err := statLibraryFile(path)
	if err != nil {
		return libraryStamp{}, err
	}
	journal, err := statLibraryFile(path + ".journal")
	return libraryStamp{checkpoint, journal}, err
}

func openLibraryLock(path string) (*os.File, error) {
	if _, err := statLibraryFile(path + ".lock"); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := lockLibraryFile(file); err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

type rowUpdate[T any] struct {
	Index int `json:"i"`
	Value T   `json:"value"`
}

type rowsUpdate[T any] struct {
	Length int            `json:"length"`
	Rows   []rowUpdate[T] `json:"rows,omitempty"`
}

func diffRows[T, U any](old, next []T, change func(T, T) (U, bool)) *rowsUpdate[U] {
	if (old == nil) == (next == nil) && len(old) == len(next) && (len(old) == 0 || &old[0] == &next[0]) {
		return nil
	}
	update := &rowsUpdate[U]{Length: len(next)}
	if next == nil {
		update.Length = -1
	}
	for i, row := range next {
		var previous T
		if i < len(old) {
			previous = old[i]
		}
		value, changed := change(previous, row)
		if changed || i >= len(old) {
			update.Rows = append(update.Rows, rowUpdate[U]{i, value})
		}
	}
	if len(old) == len(next) && (old == nil) == (next == nil) && len(update.Rows) == 0 {
		return nil
	}
	return update
}

func diffValues[T any](old, next []T) *rowsUpdate[T] {
	return diffRows(old, next, func(a, b T) (T, bool) { return b, !reflect.DeepEqual(a, b) })
}

func applyRows[T, U any](old []T, update *rowsUpdate[U], merge func(T, U) (T, error)) ([]T, error) {
	if update == nil {
		return old, nil
	}
	if update.Length == -1 && len(update.Rows) == 0 {
		return nil, nil
	}
	if update.Length < 0 || update.Length > len(old)+len(update.Rows) {
		return nil, errors.New("invalid journal row count")
	}
	next := make([]T, update.Length)
	copy(next, old)
	last := -1
	added := 0
	for _, row := range update.Rows {
		if row.Index <= last || row.Index >= len(next) {
			return nil, errors.New("invalid journal row index")
		}
		last = row.Index
		if row.Index >= len(old) {
			added++
		}
		value, err := merge(next[row.Index], row.Value)
		if err != nil {
			return nil, err
		}
		next[row.Index] = value
	}
	if added < len(next)-len(old) {
		return nil, errors.New("missing journal rows")
	}
	return next, nil
}

func restoreRows[T any](old []T, update *rowsUpdate[T]) ([]T, error) {
	return applyRows(old, update, func(_ T, value T) (T, error) { return value, nil })
}

type subscriptionUpdate struct {
	Metadata *Subscription               `json:"metadata,omitempty"`
	Items    *rowsUpdate[feedItemUpdate] `json:"items,omitempty"`
}

type feedItemState struct {
	Key      string `json:"key,omitempty"`
	Read     bool   `json:"read,omitempty"`
	Starred  bool   `json:"starred,omitempty"`
	StarType int    `json:"starType,omitempty"`
}

type feedItemUpdate struct {
	Item  *feeds.Item    `json:"item,omitempty"`
	State *feedItemState `json:"state,omitempty"`
}

func diffFeedItem(old, next feeds.Item) (feedItemUpdate, bool) {
	if reflect.DeepEqual(old, next) {
		return feedItemUpdate{Item: &next}, false
	}
	state := feedItemState{Key: next.Key, Read: next.Read, Starred: next.Starred, StarType: next.StarType}
	content := next
	content.Key, content.Read, content.Starred, content.StarType = old.Key, old.Read, old.Starred, old.StarType
	if reflect.DeepEqual(old, content) {
		return feedItemUpdate{State: &state}, true
	}
	return feedItemUpdate{Item: &next}, true
}

func mergeFeedItem(old feeds.Item, change feedItemUpdate) (feeds.Item, error) {
	if change.Item != nil {
		return *change.Item, nil
	}
	if state := change.State; state != nil {
		old.Key, old.Read, old.Starred, old.StarType = state.Key, state.Read, state.Starred, state.StarType
		return old, nil
	}
	return feeds.Item{}, errors.New("missing journal subscription item")
}

func diffSubscription(old, next Subscription) (subscriptionUpdate, bool) {
	items := diffRows(old.Feed.Items, next.Feed.Items, diffFeedItem)
	old.Feed.Items, next.Feed.Items = nil, nil
	change := subscriptionUpdate{Items: items}
	if !reflect.DeepEqual(old, next) {
		change.Metadata = &next
	}
	return change, items != nil || change.Metadata != nil
}

func mergeSubscription(old Subscription, update subscriptionUpdate) (Subscription, error) {
	items, err := applyRows(old.Feed.Items, update.Items, mergeFeedItem)
	if update.Metadata != nil {
		old = *update.Metadata
	}
	old.Feed.Items = items
	return old, err
}

type journalHeader struct {
	Version      int
	IPFSDisabled bool
	PreventSleep bool
	DesktopID    string
}

func (d data) header() journalHeader {
	return journalHeader{d.Version, d.IPFSDisabled, d.PreventSleep, d.DesktopID}
}

type libraryUpdate struct {
	Revision         uint64                          `json:"revision"`
	Header           *journalHeader                  `json:"header,omitempty"`
	Sites            *rowsUpdate[Site]               `json:"sites,omitempty"`
	Articles         *rowsUpdate[Article]            `json:"articles,omitempty"`
	Drafts           *rowsUpdate[Draft]              `json:"drafts,omitempty"`
	DraftCleanup     *rowsUpdate[DraftCleanup]       `json:"draftCleanup,omitempty"`
	DraftStaging     *rowsUpdate[DraftCleanup]       `json:"draftStaging,omitempty"`
	ArticleCleanup   *rowsUpdate[ArticleCleanup]     `json:"articleCleanup,omitempty"`
	Subscriptions    *rowsUpdate[subscriptionUpdate] `json:"subscriptions,omitempty"`
	PublishedFolders *rowsUpdate[PublishedFolder]    `json:"publishedFolders,omitempty"`
	BackupMetadata   map[string]*json.RawMessage     `json:"backupMetadata,omitempty"`
	PublishJobs      *rowsUpdate[PublishJob]         `json:"publishJobs,omitempty"`
}

func diffLibrary(old, next data) libraryUpdate {
	update := libraryUpdate{
		Revision: next.JournalRevision,
		Sites:    diffValues(old.Sites, next.Sites), Articles: diffValues(old.Articles, next.Articles),
		Drafts: diffValues(old.Drafts, next.Drafts), DraftCleanup: diffValues(old.DraftCleanup, next.DraftCleanup),
		DraftStaging: diffValues(old.DraftStaging, next.DraftStaging), ArticleCleanup: diffValues(old.ArticleCleanup, next.ArticleCleanup),
		Subscriptions:    diffRows(old.Subscriptions, next.Subscriptions, diffSubscription),
		PublishedFolders: diffValues(old.PublishedFolders, next.PublishedFolders),
		PublishJobs:      diffValues(old.PublishJobs, next.PublishJobs),
	}
	if header := next.header(); header != old.header() {
		update.Header = &header
	}
	if !reflect.DeepEqual(old.BackupMetadata, next.BackupMetadata) {
		update.BackupMetadata = make(map[string]*json.RawMessage)
		for key := range old.BackupMetadata {
			if _, present := next.BackupMetadata[key]; !present {
				update.BackupMetadata[key] = nil
			}
		}
		for key, value := range next.BackupMetadata {
			if !bytes.Equal(value, old.BackupMetadata[key]) {
				update.BackupMetadata[key] = &value
			}
		}
	}
	return update
}

func (update libraryUpdate) apply(d data) (data, error) {
	if update.Revision != d.JournalRevision+1 {
		return data{}, errors.New("nonconsecutive library journal revision")
	}
	var errs []error
	var err error
	d.Sites, err = restoreRows(d.Sites, update.Sites)
	errs = append(errs, err)
	d.Articles, err = restoreRows(d.Articles, update.Articles)
	errs = append(errs, err)
	d.Drafts, err = restoreRows(d.Drafts, update.Drafts)
	errs = append(errs, err)
	d.DraftCleanup, err = restoreRows(d.DraftCleanup, update.DraftCleanup)
	errs = append(errs, err)
	d.DraftStaging, err = restoreRows(d.DraftStaging, update.DraftStaging)
	errs = append(errs, err)
	d.ArticleCleanup, err = restoreRows(d.ArticleCleanup, update.ArticleCleanup)
	errs = append(errs, err)
	d.Subscriptions, err = applyRows(d.Subscriptions, update.Subscriptions, mergeSubscription)
	errs = append(errs, err)
	d.PublishedFolders, err = restoreRows(d.PublishedFolders, update.PublishedFolders)
	errs = append(errs, err)
	d.PublishJobs, err = restoreRows(d.PublishJobs, update.PublishJobs)
	errs = append(errs, err)
	if err := errors.Join(errs...); err != nil {
		return data{}, err
	}
	if update.Header != nil {
		h := update.Header
		d.Version, d.IPFSDisabled, d.PreventSleep, d.DesktopID = h.Version, h.IPFSDisabled, h.PreventSleep, h.DesktopID
	}
	if len(update.BackupMetadata) != 0 && d.BackupMetadata == nil {
		d.BackupMetadata = make(map[string]json.RawMessage)
	}
	for key, value := range update.BackupMetadata {
		if value == nil {
			delete(d.BackupMetadata, key)
		} else {
			d.BackupMetadata[key] = *value
		}
	}
	d.JournalRevision = update.Revision
	return d, nil
}

type journalRecord struct {
	Checkpoint string          `json:"checkpoint"`
	Checksum   uint32          `json:"crc32"`
	Update     json.RawMessage `json:"update"`
}

func libraryFileHash(contents []byte) string {
	sum := sha256.Sum256(contents)
	return hex.EncodeToString(sum[:])
}

func encodeJournalRecord(base string, update libraryUpdate) ([]byte, error) {
	payload, err := json.Marshal(update)
	if err != nil {
		return nil, err
	}
	return json.Marshal(journalRecord{Checkpoint: base, Checksum: crc32.ChecksumIEEE(payload), Update: payload})
}

func replayJournal(log []byte, base string, parsed data) (data, int64, error) {
	var offset int64
	for entry := 1; len(log) != 0; entry++ {
		line, rest, complete := bytes.Cut(log, []byte("\n"))
		if !complete {
			break
		}
		// This is the previous development format. Its positional updates
		// cannot be checked against the snapshot they were written for.
		if bytes.HasPrefix(line, []byte("{\"revision\":")) {
			return data{}, 0, errors.New("旧版开发日志缺少快照校验，已保留原文件。请使用生成该日志的版本核对配套资料库")
		}
		marker, next, committed := bytes.Cut(rest, []byte("\n"))
		if !committed {
			break // The writer never acknowledged an append without a complete marker.
		}
		if len(marker) != 0 {
			return data{}, 0, fmt.Errorf("资料库日志第 %d 条的提交标记无效，已保留原文件", entry)
		}
		offset += int64(len(log) - len(next))
		log = next

		var record journalRecord
		if err := json.Unmarshal(line, &record); err != nil {
			return data{}, 0, fmt.Errorf("资料库日志第 %d 条已提交记录损坏，已保留原文件：%w", entry, err)
		}
		if len(record.Update) == 0 || crc32.ChecksumIEEE(record.Update) != record.Checksum {
			return data{}, 0, fmt.Errorf("资料库日志第 %d 条已提交记录校验失败，已保留原文件", entry)
		}
		if record.Checkpoint != base {
			return data{}, 0, errors.New("资料库快照与日志不匹配，已保留原文件。请恢复同一份备份中的快照和日志")
		}
		var update libraryUpdate
		if err := json.Unmarshal(record.Update, &update); err != nil {
			return data{}, 0, fmt.Errorf("资料库日志第 %d 条更新无效，已保留原文件：%w", entry, err)
		}
		var err error
		parsed, err = update.apply(parsed)
		if err != nil {
			return data{}, 0, fmt.Errorf("资料库日志第 %d 条无法回放，已保留原文件：%w", entry, err)
		}
	}
	return parsed, offset, nil
}

func (s *Store) readDisk() ([]byte, data, libraryDisk, error) {
	lock, err := openLibraryLock(s.path)
	if err != nil {
		return nil, data{}, libraryDisk{}, err
	}
	defer lock.Close()
	stamp, err := libraryFiles(s.path)
	disk := libraryDisk{stamp: stamp}
	if err != nil {
		return nil, data{}, disk, err
	}
	if !stamp.checkpoint.exists {
		if stamp.journal.exists {
			return nil, data{}, disk, errors.New("资料库日志缺少对应的快照")
		}
		return nil, data{}, disk, nil
	}
	base, err := os.ReadFile(s.path)
	if err != nil {
		return nil, data{}, disk, err
	}
	var parsed data
	if err := json.Unmarshal(base, &parsed); err != nil {
		return nil, data{}, disk, fmt.Errorf("read library: %w", err)
	}
	disk.checkpointVersion = parsed.Version
	disk.checkpointHash = libraryFileHash(base)
	if !stamp.journal.exists {
		return base, parsed, disk, nil
	}
	log, err := os.ReadFile(s.path + ".journal")
	if err != nil {
		return nil, data{}, disk, err
	}
	// Checkpoint replacement precedes log removal. The old file can be
	// discarded only when it matches the exact log covered by the checkpoint.
	if parsed.CompactedJournal != "" && libraryFileHash(log) == parsed.CompactedJournal {
		return base, parsed, disk, nil
	}
	parsed, disk.journalOffset, err = replayJournal(log, disk.checkpointHash, parsed)
	if err != nil {
		return nil, data{}, disk, err
	}
	return base, parsed, disk, nil
}

func (s *Store) appendUpdate(payload []byte) error {
	file, err := os.OpenFile(s.path+".journal", os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	start := s.disk.journalOffset
	if err := appendJournalRecord(file, s.disk.stamp.journal.size, start, payload); err != nil {
		return errors.Join(err, s.rollbackJournalAppend(file, start))
	}
	_ = file.Close()
	s.disk.journalOffset += int64(len(payload) + 1 + len(journalCommit))
	return nil
}

func appendJournalRecord(file *os.File, size, start int64, payload []byte) error {
	if size != start {
		if err := file.Truncate(start); err != nil {
			return err
		}
	}
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return err
	}
	if _, err := file.Write(append(payload, '\n')); err != nil {
		return err
	}
	// Flush the checked record before making its commit marker visible.
	if err := file.Sync(); err != nil {
		return err
	}
	if _, err := file.WriteString(journalCommit); err != nil {
		return err
	}
	return file.Sync()
}

// rollbackJournalAppend runs under the cross-process lock after a failed append.
func (s *Store) rollbackJournalAppend(file *os.File, start int64) error {
	s.disk.needsReload = true
	err := file.Truncate(start)
	if err == nil {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	stamp, err := libraryFiles(s.path)
	if err != nil {
		return err
	}
	if stamp.checkpoint != s.disk.stamp.checkpoint || !stamp.journal.exists || stamp.journal.size != start {
		return ErrLibraryChanged
	}
	s.disk.stamp, s.disk.needsReload = stamp, false
	return nil
}
