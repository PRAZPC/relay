package persistence

import (
	"os"
	"syscall"
	"unsafe"
)

var lockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")
var moveFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")

func replaceLog(source, target string) (bool, error) {
	from, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return false, err
	}
	to, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return false, err
	}
	const replaceExisting, writeThrough = 1, 8
	ok, _, err := moveFileEx.Call(uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(to)), replaceExisting|writeThrough)
	if ok == 0 {
		return false, err
	}
	return true, nil
}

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
