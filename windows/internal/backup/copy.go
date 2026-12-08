package backup

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"windows/internal/buildcache"
)

// CopyTree copies a backup into an owned empty staging directory without its key.
func CopyTree(source, destination string) error {
	return CopyCachedTree(source, destination, nil)
}

func CopyCachedTree(source, destination string, cache *buildcache.Cache) error {
	return copyTree(source, destination, false, false, cache)
}

// CopyWithKey is for a temporary private staging directory, never an archive.
func CopyWithKey(source, destination string) error {
	return copyTree(source, destination, true, false, nil)
}

// LinkPublicTree is used for aliases of a completed, immutable public article.
func LinkPublicTree(source, destination string) error {
	return copyTree(source, destination, true, true, nil)
}

// InstallGeneratedTree replaces an owned output directory with a staged tree.
func InstallGeneratedTree(source, target string) error {
	info, err := os.Lstat(target)
	if errors.Is(err, os.ErrNotExist) {
		return os.Rename(source, target)
	}
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("生成目录无效")
	}
	rollback, err := os.MkdirTemp(filepath.Dir(target), ".generated-previous-")
	if err != nil {
		return err
	}
	previous := filepath.Join(rollback, "output")
	if err := os.Rename(target, previous); err != nil {
		_ = os.Remove(rollback)
		return err
	}
	if err := os.Rename(source, target); err != nil {
		if restoreErr := os.Rename(previous, target); restoreErr != nil {
			return errors.Join(err, fmt.Errorf("无法自动恢复原生成目录 %s：%w", previous, restoreErr))
		}
		_ = os.Remove(rollback)
		return err
	}
	_ = os.RemoveAll(rollback)
	return nil
}

func copyTree(source, destination string, includeKey, link bool, cache *buildcache.Cache) error {
	seen := map[string]bool{}
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if !SafeName(entry.Name()) {
			return fmt.Errorf("不支持的备份文件名：%s", rel)
		}
		folded := strings.ToLower(rel)
		if seen[folded] {
			return fmt.Errorf("备份存在大小写冲突：%s", rel)
		}
		seen[folded] = true
		if !includeKey && strings.EqualFold(rel, "planet.key") {
			return nil
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || (!info.IsDir() && !info.Mode().IsRegular()) {
			return fmt.Errorf("备份包含不支持的链接或特殊文件：%s", rel)
		}
		target := filepath.Join(destination, rel)
		if info.IsDir() {
			return os.Mkdir(target, 0700)
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		defer input.Close()
		opened, err := input.Stat()
		if err != nil || !os.SameFile(info, opened) || !opened.Mode().IsRegular() {
			return errors.New("备份文件在复制期间发生变化")
		}
		if link && os.Link(path, target) == nil {
			return nil
		}
		return cache.Copy(target, input)
	})
}

// OverlayTree replaces generated files in an owned staging directory while
// retaining unrelated files; neither source nor destination may contain links.
func OverlayTree(source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if !SafeName(entry.Name()) || strings.EqualFold(rel, "planet.key") {
			return errors.New("生成文件路径无效")
		}
		info, err := os.Lstat(path)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return errors.New("生成文件无效")
		}
		target := filepath.Join(destination, rel)
		existing, statErr := os.Lstat(target)
		if info.IsDir() {
			if errors.Is(statErr, os.ErrNotExist) {
				return os.Mkdir(target, 0700)
			}
			if statErr != nil || !existing.IsDir() || existing.Mode()&os.ModeSymlink != 0 {
				return errors.New("目标目录无效")
			}
			return nil
		}
		if !info.Mode().IsRegular() {
			return errors.New("生成文件无效")
		}
		if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
			return statErr
		}
		if statErr == nil && !existing.Mode().IsRegular() {
			return errors.New("目标文件无效")
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		defer input.Close()
		output, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil {
			return err
		}
		_, err = io.Copy(output, input)
		if closeErr := output.Close(); err == nil {
			err = closeErr
		}
		return err
	})
}
