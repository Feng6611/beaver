package main

import (
	"os"
	"syscall"
	"unsafe"
)

func terminal(file *os.File) bool {
	var term syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, file.Fd(), syscall.TIOCGETA, uintptr(unsafe.Pointer(&term)))
	return errno == 0
}
