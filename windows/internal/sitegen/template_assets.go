package sitegen

import (
	"crypto/sha256"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"windows/internal/backup"
	"windows/internal/buildcache"
)

func stageTemplateAssets(dir, templateDir string, refresh bool, cache *buildcache.Cache) error {
	source := filepath.Join(templateDir, "assets")
	sourceInfo, err := os.Lstat(source)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	hasSource := err == nil && sourceInfo.IsDir()
	if err == nil && sourceInfo.Mode()&os.ModeSymlink != 0 {
		return errors.New("模板资源目录包含链接")
	}
	if !hasSource && !refresh {
		return nil
	}
	target := filepath.Join(dir, "assets")
	targetInfo, err := os.Lstat(target)
	if err == nil {
		if !refresh || !targetInfo.IsDir() || targetInfo.Mode()&os.ModeSymlink != 0 {
			return &os.PathError{Op: "stage", Path: target, Err: os.ErrExist}
		}
		want := map[string][sha256.Size]byte{}
		if hasSource {
			want, err = templateAssetDigests(source, true)
			if err != nil {
				return err
			}
		}
		if have, err := templateAssetDigests(target, false); err == nil && maps.Equal(have, want) {
			return nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	} else if !hasSource {
		return nil
	}

	staged, err := os.MkdirTemp(dir, ".template-assets-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staged)
	if hasSource {
		if err := backup.CopyCachedTree(source, staged, cache); err != nil {
			return err
		}
	}
	return backup.InstallGeneratedTree(staged, target)
}

func templateAssetDigests(root string, excludeKey bool) (map[string][sha256.Size]byte, error) {
	digests := make(map[string][sha256.Size]byte)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == "." {
			return err
		}
		if excludeKey && strings.EqualFold(rel, "planet.key") {
			return nil
		}
		if entry.IsDir() {
			digests[filepath.ToSlash(rel)+"/"] = [sha256.Size]byte{}
			return nil
		}
		if !entry.Type().IsRegular() {
			return errors.New("模板资源包含链接或特殊文件")
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		info, err := entry.Info()
		if err != nil {
			return err
		}
		actual, err := file.Stat()
		if err != nil || !actual.Mode().IsRegular() || !os.SameFile(info, actual) {
			return errors.New("模板资源在读取时发生变化")
		}
		digest := sha256.New()
		if _, err := io.Copy(digest, file); err != nil {
			return err
		}
		var checksum [sha256.Size]byte
		digest.Sum(checksum[:0])
		digests[filepath.ToSlash(rel)] = checksum
		return nil
	})
	return digests, err
}
