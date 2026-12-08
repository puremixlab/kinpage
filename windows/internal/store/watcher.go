package store

import (
	"context"
	"strings"
	"time"
)

// PreventSleep returns whether the user enabled system sleep prevention.
func (s *Store) PreventSleep() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.PreventSleep
}

// SetPreventSleep persists the prevent-sleep preference.
func (s *Store) SetPreventSleep(enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.PreventSleep == enabled {
		return nil
	}
	next := s.data
	next.PreventSleep = enabled
	return s.write(next)
}

// ReloadIfExternallyModified checks whether the checkpoint or journal was
// modified by an external process since the last load/write and reloads it
// atomically if valid. Returns true when an external change was applied.
func (s *Store) ReloadIfExternallyModified() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	stamp, err := libraryFiles(s.path)
	if err != nil {
		return false, err
	}
	if !stamp.checkpoint.exists && !stamp.journal.exists || !s.disk.needsReload && stamp == s.disk.stamp {
		return false, nil
	}
	raw, parsed, disk, err := s.readDisk()
	if err != nil {
		return false, err
	}
	if raw == nil {
		return false, nil
	}
	if parsed.Version == 0 {
		parsed.Version = 1
	}
	if s.data.DesktopID != "" && !strings.EqualFold(parsed.DesktopID, s.data.DesktopID) {
		return false, ErrPublishDesktopMismatch
	}
	s.data = parsed
	s.disk = disk
	s.signalPublishJobChanges()
	return true, nil
}

// WatchExternalChanges checks the library files at the given interval and invokes
// onChange whenever an external modification is detected and loaded.
func (s *Store) WatchExternalChanges(ctx context.Context, interval time.Duration, onChange func()) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if changed, err := s.ReloadIfExternallyModified(); err == nil && changed && onChange != nil {
				onChange()
			}
		}
	}
}
