//go:build windows

package main

import (
	"sync"
	"syscall"
	"unsafe"
)

var (
	procCreateMutexW = syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW")
	procCloseHandle  = syscall.NewLazyDLL("kernel32.dll").NewProc("CloseHandle")
	procMessageBoxW  = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	singleMu         sync.Mutex
)

// acquireSingleInstance creates the named mutex for root. The second
// result is false when another process of the same install already holds
// it. A failure to create the mutex never blocks startup.
func acquireSingleInstance(root string) (func(), bool) {
	name := singleInstanceMutexName(root)
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return func() {}, true
	}
	handle, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(p)))
	if handle == 0 {
		return func() {}, true
	}
	const errorAlreadyExists = syscall.Errno(183)
	if errno, ok := callErr.(syscall.Errno); ok && errno == errorAlreadyExists {
		_, _, _ = procCloseHandle.Call(handle)
		return nil, false
	}
	singleMu.Lock()
	singleInstanceHandle = handle
	singleMu.Unlock()
	return func() {
		singleMu.Lock()
		if singleInstanceHandle == handle {
			_, _, _ = procCloseHandle.Call(handle)
			singleInstanceHandle = 0
		}
		singleMu.Unlock()
	}, true
}

var singleInstanceHandle uintptr

// showAlreadyRunning tells the user why the second launch exits.
func showAlreadyRunning() {
	title, _ := syscall.UTF16PtrFromString("asmrTransl")
	msg, _ := syscall.UTF16PtrFromString("asmrTransl 已经在运行。\n\n如需同时运行多个实例，请在「工作台 → 高级选项 → 允许同时运行多个实例」中开启并重启。")
	const mbOK, mbIconInformation = 0x0, 0x40
	_, _, _ = procMessageBoxW.Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), mbOK|mbIconInformation)
}
