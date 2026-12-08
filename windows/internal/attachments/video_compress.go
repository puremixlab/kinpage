package attachments

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"windows/internal/mediainfo"
	"windows/internal/store"
)

// CompressDraftVideo transcodes a draft's attached video using ffmpeg into a
// temporary file and atomically replaces the original attachment on success.
func CompressDraftVideo(root string, library *store.Store, siteID, draftID, name, preset string) (store.Draft, error) {
	return CompressDraftVideoContext(context.Background(), root, library, siteID, draftID, name, preset, nil)
}

func CompressDraftVideoContext(parent context.Context, root string, library *store.Store, siteID, draftID, name, preset string, commitLock sync.Locker) (store.Draft, error) {
	if !validName(name) || attachmentKind(name) != "video" {
		return store.Draft{}, errors.New("只能压缩视频附件")
	}
	_, draft, _, err := library.DraftSnapshot(siteID, draftID)
	if err != nil {
		return store.Draft{}, err
	}
	if !slices.Contains(draft.Attachments, name) {
		return store.Draft{}, errors.New("视频附件未登记")
	}
	dir, err := managedDir(root, "drafts", siteID, draftID, false)
	if err != nil {
		return store.Draft{}, err
	}
	srcPath := filepath.Join(dir, name)
	original, err := os.Lstat(srcPath)
	if err != nil || !original.Mode().IsRegular() {
		return store.Draft{}, errors.New("视频附件文件不存在")
	}
	tmp, err := os.CreateTemp(dir, ".compress-*.mp4")
	if err != nil {
		return store.Draft{}, err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := tmp.Close(); err != nil {
		return store.Draft{}, err
	}

	ctx, cancel := context.WithTimeout(parent, 15*time.Minute)
	defer cancel()
	if err := mediainfo.CompressVideo(ctx, srcPath, tmpPath, preset); err != nil {
		return store.Draft{}, err
	}
	if commitLock != nil {
		commitLock.Lock()
		defer commitLock.Unlock()
	}
	if err := ctx.Err(); err != nil {
		return store.Draft{}, err
	}
	_, draft, _, err = library.DraftSnapshot(siteID, draftID)
	if err != nil || !slices.Contains(draft.Attachments, name) {
		return store.Draft{}, errors.New("视频附件已移除")
	}
	current, err := os.Lstat(srcPath)
	if err != nil || !os.SameFile(original, current) || original.Size() != current.Size() || !original.ModTime().Equal(current.ModTime()) {
		return store.Draft{}, errors.New("视频附件已更改，请重新压缩")
	}
	if err := os.Rename(tmpPath, srcPath); err != nil {
		return store.Draft{}, err
	}
	return draft, nil
}
