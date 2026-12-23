//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

func initConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	setCP := kernel32.NewProc("SetConsoleOutputCP")
	setCPIn := kernel32.NewProc("SetConsoleCP")
	setCP.Call(uintptr(65001))
	setCPIn.Call(uintptr(65001))

	out := syscall.Handle(os.Stdout.Fd())
	var mode uint32
	getMode := kernel32.NewProc("GetConsoleMode")
	setMode := kernel32.NewProc("SetConsoleMode")
	r, _, _ := getMode.Call(uintptr(out), uintptr(unsafe.Pointer(&mode)))
	if r != 0 {
		const enableVirtualTerminalProcessing = 0x0004
		setMode.Call(uintptr(out), uintptr(mode|enableVirtualTerminalProcessing))
	}
}
