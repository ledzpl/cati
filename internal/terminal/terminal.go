package terminal

import (
	"syscall"
	"unsafe"
)

const (
	DefaultWidth  = 80
	DefaultHeight = 40
)

type Size struct {
	Width  int
	Height int
}

func IsTerminal(fd uintptr) bool {
	var ws winsize
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws)))
	return errno == 0
}

func GetSize(fd uintptr) Size {
	var ws winsize
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws)))
	if errno != 0 || ws.Col == 0 {
		return Size{Width: DefaultWidth, Height: DefaultHeight}
	}

	height := int(ws.Row)
	if height == 0 {
		height = DefaultHeight
	}
	return Size{Width: int(ws.Col), Height: height}
}

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}
