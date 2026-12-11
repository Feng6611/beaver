package apply

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

func (OSFS) Move(oldPath, newPath string) error {
	oldName, err := syscall.BytePtrFromString(oldPath)
	if err != nil {
		return err
	}
	newName, err := syscall.BytePtrFromString(newPath)
	if err != nil {
		return err
	}
	// Darwin renameatx_np(AT_FDCWD, from, AT_FDCWD, to, RENAME_EXCL).
	const renameatx, renameExclusive = 488, 0x4
	atCWD := ^uintptr(1) // AT_FDCWD = -2.
	_, _, errno := syscall.Syscall6(renameatx, atCWD, uintptr(unsafe.Pointer(oldName)), atCWD, uintptr(unsafe.Pointer(newName)), renameExclusive, 0)
	runtime.KeepAlive(oldName)
	runtime.KeepAlive(newName)
	if errno != 0 {
		return &os.LinkError{Op: "rename", Old: oldPath, New: newPath, Err: errno}
	}
	return nil
}
