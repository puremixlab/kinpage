package attachments

import (
	"bytes"
	"errors"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"

	"windows/internal/store"
)

// StageMobileImage writes the confirmed JPEG before its article and task are committed.
func StageMobileImage(root string, article store.Article, name string, data []byte) (func(), error) {
	if name != store.MobileImageName(data) || len(data) > store.MaxMobileImageBytes {
		return nil, store.ErrInvalidPublication
	}
	config, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width > 1800 || config.Height > 1800 {
		return nil, store.ErrInvalidPublication
	}
	if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
		return nil, store.ErrInvalidPublication
	}
	dir, err := ownedDir(root, article.SiteID, article.ID, true)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, name)
	if _, err := os.Lstat(path); err == nil {
		if MatchesMobileImage(path, name) {
			return func() {}, nil
		}
		return nil, store.ErrPublishConflict
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	file, err := os.CreateTemp(dir, ".mobile-photo-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(data); err == nil {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return nil, err
	}
	if err = os.Rename(file.Name(), path); err != nil {
		return nil, err
	}
	return func() { _ = os.Remove(path) }, nil
}

// MatchesMobileImage checks the bytes in the staged site against the confirmed image name.
func MatchesMobileImage(path, name string) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > store.MaxMobileImageBytes {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	current, err := file.Stat()
	if err != nil || !os.SameFile(info, current) {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(file, store.MaxMobileImageBytes+1))
	return err == nil && len(data) > 0 && len(data) <= store.MaxMobileImageBytes && store.MobileImageName(data) == name
}
