//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

// prepareConsole turns on ANSI sequences and UTF-8 output for the Windows console.
// Pipelines are left alone so redirected output stays plain text, as in the C# app.
// The previous code page is restored on exit so the parent shell is unchanged.
func prepareConsole() bool {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getMode := kernel32.NewProc("GetConsoleMode")
	setMode := kernel32.NewProc("SetConsoleMode")
	getCP := kernel32.NewProc("GetConsoleOutputCP")
	setCP := kernel32.NewProc("SetConsoleOutputCP")

	handle := syscall.Handle(os.Stdout.Fd())
	var mode uint32
	ok, _, _ := getMode.Call(uintptr(handle), uintptr(unsafe.Pointer(&mode)))
	if ok == 0 {
		return false
	}

	const enableVirtualTerminalProcessing = 0x0004
	setMode.Call(uintptr(handle), uintptr(mode|enableVirtualTerminalProcessing))

	previous, _, _ := getCP.Call()
	setCP.Call(65001)
	restoreConsole = func() {
		setCP.Call(previous)
	}
	return true
}
