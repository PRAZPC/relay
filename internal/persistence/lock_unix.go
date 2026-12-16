//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package persistence

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

func lockFile(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

func replaceLog(source, target string) (bool, error) {
	if err := os.Rename(source, target); err != nil {
		return false, err
	}
	dir, err := os.Open(filepath.Dir(target))
	if err != nil {
		return true, err
	}
	return true, errors.Join(dir.Sync(), dir.Close())
}
