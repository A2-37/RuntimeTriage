package main

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	consoleDLL = syscall.NewLazyDLL("kernel32.dll")
	getConsole = consoleDLL.NewProc("GetConsoleMode")
	setConsole = consoleDLL.NewProc("SetConsoleMode")
)

func terminalColor(f *os.File) (bool, func()) {
	handle := f.Fd()
	var mode uint32
	const ansiMode = 0x0001 | 0x0004 // Processed output and virtual terminal sequences.
	if ok, _, _ := getConsole.Call(handle, uintptr(unsafe.Pointer(&mode))); ok == 0 {
		return false, func() {}
	}
	if mode&ansiMode == ansiMode {
		return true, func() {}
	}
	if ok, _, _ := setConsole.Call(handle, uintptr(mode|ansiMode)); ok == 0 {
		return false, func() {}
	}
	return true, func() { setConsole.Call(handle, uintptr(mode)) }
}
