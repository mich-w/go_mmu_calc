package main

import (
	"syscall"
	"unsafe"
)

const enableVirtualTerminalProcessing = 0x0004

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleMode        = kernel32.NewProc("SetConsoleMode")
	procGetConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
)

// enableANSI turns on ANSI escape handling, which older Windows consoles leave
// off by default. It returns false only if stdout is a console that cannot
// display ANSI colours.
func enableANSI() bool {
	var mode uint32
	if err := syscall.GetConsoleMode(syscall.Stdout, &mode); err != nil {
		return true // not a console (file, pipe, Git Bash): leave output as is
	}
	if mode&enableVirtualTerminalProcessing != 0 {
		return true
	}
	ok, _, _ := procSetConsoleMode.Call(uintptr(syscall.Stdout), uintptr(mode|enableVirtualTerminalProcessing))
	return ok != 0
}

// ownsConsole reports whether this is the only process attached to the console,
// meaning the window was opened for it (e.g. by a double-click) and will close
// when it exits.
func ownsConsole() bool {
	var pids [2]uint32
	n, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	return n == 1
}
