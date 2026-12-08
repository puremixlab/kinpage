package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"

	"windows/internal/feeds"
)

const journalLimit = 4 << 20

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
	journalOffset     int64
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
	if !stamp.journal.exists {
		return base, parsed, disk, nil
	}
	log, err := os.ReadFile(s.path + ".journal")
	if err != nil {
		return nil, data{}, disk, err
	}
	// An interrupted append may leave a partial final line. Every committed
	// record ends with a newline. Before the next append this tail is removed.
	disk.journalOffset = int64(bytes.LastIndexByte(log, '\n') + 1)
	for line := range bytes.SplitSeq(log[:disk.journalOffset], []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var update libraryUpdate
		if err := json.Unmarshal(line, &update); err != nil {
			return nil, data{}, disk, fmt.Errorf("损坏的资料库日志: %w", err)
		}
		if update.Revision <= parsed.JournalRevision {
			continue
		}
		parsed, err = update.apply(parsed)
		if err != nil {
			return nil, data{}, disk, fmt.Errorf("损坏的资料库日志: %w", err)
		}
	}
	return base, parsed, disk, nil
}

func (s *Store) appendUpdate(payload []byte) error {
	file, err := os.OpenFile(s.path+".journal", os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer file.Close()
	start := s.disk.journalOffset
	if s.disk.stamp.journal.size != start {
		if err := file.Truncate(start); err != nil {
			return err
		}
	}
	if _, err = file.Seek(start, io.SeekStart); err != nil {
		return err
	}
	payload = append(payload, '\n')
	if _, err = file.Write(payload); err == nil {
		err = file.Sync()
	}
	if err != nil {
		return errors.Join(err, file.Truncate(start), file.Sync())
	}
	s.disk.journalOffset += int64(len(payload))
	return nil
}
