//go:build !windows

package store

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

func lockLibraryFile(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
}

func replaceLibraryCheckpoint(source, target string) error {
	if err := os.Rename(source, target); err != nil {
		return err
	}
	parent, err := os.Open(filepath.Dir(target))
	if err != nil {
		return err
	}
	return errors.Join(parent.Sync(), parent.Close())
}
