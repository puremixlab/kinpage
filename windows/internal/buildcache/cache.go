// Package buildcache reuses immutable files across private publication snapshots.
package buildcache

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
)

const maxObjectSize = 256 << 20
const minGeneratedObjectSize = 8 << 10

type Cache struct {
	dir       string
	namespace string
}

func Open(dir, namespace string) *Cache {
	if os.MkdirAll(dir, 0700) != nil {
		return nil
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil
	}
	return &Cache{dir: dir, namespace: namespace}
}

func (c *Cache) Key(parts ...string) string {
	h := sha256.New()
	var size [8]byte
	binary.LittleEndian.PutUint64(size[:], uint64(len(c.namespace)))
	_, _ = h.Write(size[:])
	_, _ = h.Write([]byte(c.namespace))
	for _, part := range parts {
		binary.LittleEndian.PutUint64(size[:], uint64(len(part)))
		_, _ = h.Write(size[:])
		_, _ = h.Write([]byte(part))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (c *Cache) object(key string) string {
	return filepath.Join(c.dir, key)
}

func (c *Cache) Restore(key, target string) bool {
	if c == nil {
		return false
	}
	source := c.object(key)
	info, err := os.Lstat(source)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxObjectSize {
		return false
	}
	if err := os.Link(source, target); err == nil {
		return true
	}
	input, err := os.Open(source)
	if err != nil {
		return false
	}
	defer input.Close()
	return copyNewFile(target, input) == nil
}

// Remember references a completed file. Callers only pass files from a staging
// tree that has no subsequent in-place writers.
func (c *Cache) Remember(key, source string) {
	if c == nil {
		return
	}
	if info, err := os.Lstat(source); err == nil && info.Mode().IsRegular() && info.Size() <= maxObjectSize {
		if err := os.Link(source, c.object(key)); err != nil && !errors.Is(err, os.ErrExist) {
			input, err := os.Open(source)
			if err != nil {
				return
			}
			defer input.Close()
			tmp, err := os.CreateTemp(c.dir, ".object-")
			if err != nil {
				return
			}
			defer os.Remove(tmp.Name())
			_, copyErr := io.Copy(tmp, input)
			if err := errors.Join(copyErr, tmp.Close()); err == nil {
				_ = os.Rename(tmp.Name(), c.object(key))
			}
		}
	}
}

func (c *Cache) Write(target string, content []byte) error {
	if c == nil {
		return os.WriteFile(target, content, 0600)
	}
	var key string
	// Small generated files cost less to write than to locate and link.
	if len(content) >= minGeneratedObjectSize && len(content) <= maxObjectSize {
		digest := sha256.Sum256(content)
		key = c.Key("file", hex.EncodeToString(digest[:]))
		if c.Restore(key, target) {
			return nil
		}
	}
	err := copyNewFile(target, bytes.NewReader(content))
	if errors.Is(err, os.ErrExist) {
		// Several generators may write the same path. Replace that link rather
		// than truncating the immutable object shared by older snapshots.
		tmp, err := os.CreateTemp(filepath.Dir(target), ".replace-*")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		_, writeErr := tmp.Write(content)
		if err := errors.Join(writeErr, tmp.Close()); err != nil {
			return err
		}
		if err := os.Rename(tmp.Name(), target); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if key != "" {
		c.Remember(key, target)
	}
	return nil
}

func (c *Cache) Text(key string, generate func() (string, error)) (string, error) {
	if c == nil {
		return generate()
	}
	path := c.object(key)
	if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() && info.Size() <= maxObjectSize {
		if content, err := os.ReadFile(path); err == nil {
			return string(content), nil
		}
	}
	text, err := generate()
	if err != nil || len(text) > maxObjectSize {
		return text, err
	}
	if tmp, err := os.CreateTemp(c.dir, ".text-"); err == nil {
		defer os.Remove(tmp.Name())
		_, writeErr := io.WriteString(tmp, text)
		if err := errors.Join(writeErr, tmp.Close()); err == nil {
			_ = os.Rename(tmp.Name(), path)
		}
	}
	return text, nil
}

// Copy hashes the registered input and never links the live attachment itself.
func (c *Cache) Copy(target string, input *os.File) error {
	if c == nil {
		return copyNewFile(target, input)
	}
	if info, err := input.Stat(); err == nil && info.Size() > maxObjectSize {
		return copyNewFile(target, input)
	}
	hash := sha256.New()
	n, err := io.Copy(hash, input)
	if err != nil {
		return err
	}
	digest := hex.EncodeToString(hash.Sum(nil))
	key := c.Key("file", digest)
	if n <= maxObjectSize && c.Restore(key, target) {
		return nil
	}
	if _, err := input.Seek(0, io.SeekStart); err != nil {
		return err
	}
	hash.Reset()
	if err := copyNewFile(target, io.TeeReader(input, hash)); err != nil {
		return err
	}
	if hex.EncodeToString(hash.Sum(nil)) != digest {
		_ = os.Remove(target)
		return errors.New("附件在构建过程中发生了变更")
	}
	c.Remember(key, target)
	return nil
}

func (c *Cache) FileKey(kind, path string) string {
	if c == nil {
		return ""
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	in, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer in.Close()
	actual, err := in.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return ""
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, in); err != nil {
		return ""
	}
	return c.Key(kind, hex.EncodeToString(hash.Sum(nil)))
}

func copyNewFile(target string, source io.Reader) error {
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, source)
	if err := errors.Join(copyErr, out.Close()); err != nil {
		_ = os.Remove(target)
		return err
	}
	return nil
}

// Trim limits the bytes retained by the cache. Active snapshots remain valid
// when a cache reference to an already linked object is removed.
func (c *Cache) Trim(limit int64) {
	if c == nil {
		return
	}
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	var total int64
	var files []os.FileInfo
	for _, entry := range entries {
		if len(entry.Name()) != sha256.Size*2 {
			continue
		}
		if _, err := hex.DecodeString(entry.Name()); err != nil {
			continue
		}
		if info, err := entry.Info(); err == nil && info.Mode().IsRegular() {
			files = append(files, info)
			total += info.Size()
		}
	}
	if total <= limit {
		return
	}
	sort.Slice(files, func(i, j int) bool { return files[i].ModTime().Before(files[j].ModTime()) })
	for _, file := range files {
		if total <= limit {
			break
		}
		if err := os.Remove(c.object(file.Name())); err == nil {
			total -= file.Size()
		}
	}
}
