//go:build !darwin && !dragonfly && !freebsd && !linux && !netbsd && !openbsd && !windows

package persistence

import (
	"errors"
	"os"
)

func lockFile(*os.File) error {
	return errors.New("AOF file locking is unavailable on this platform")
}

func replaceLog(string, string) (bool, error) {
	return false, errors.New("AOF replacement is unavailable on this platform")
}
