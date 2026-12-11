package persistence

import (
	"os"
	"syscall"
	"unsafe"
)

var lockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")

func lockFile(file *os.File) error {
	const (
		failImmediately = 1
		exclusiveLock   = 2
	)
	var region syscall.Overlapped
	// Lock the first byte, including when the file is empty. Closing releases it.
	ok, _, err := lockFileEx.Call(file.Fd(), exclusiveLock|failImmediately, 0, 1, 0, uintptr(unsafe.Pointer(&region)))
	if ok == 0 {
		return err
	}
	return nil
}
