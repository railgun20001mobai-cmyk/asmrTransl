//go:build windows

package subtitle

import (
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var procMultiByteToWideChar = syscall.NewLazyDLL("kernel32.dll").NewProc("MultiByteToWideChar")

// decodeLegacy tries the common Chinese and Japanese Windows code pages
// through MultiByteToWideChar so subtitles made by older tools open
// without requiring a pure-Go codec table.
func decodeLegacy(data []byte) (string, string, bool) {
	if len(data) == 0 {
		return "", "", false
	}
	candidates := []struct {
		cp   uint32
		name string
	}{
		{54936, "gb18030"},
		{936, "gbk"},
		{932, "cp932"},
		{950, "big5"},
	}
	for _, c := range candidates {
		if text, ok := decodeCodePage(data, c.cp); ok {
			return text, c.name, true
		}
	}
	return "", "", false
}

func decodeCodePage(data []byte, cp uint32) (string, bool) {
	if len(data) == 0 {
		return "", false
	}
	// MB_ERR_INVALID_CHARS = 0x8: fail instead of silently replacing bytes
	// so the next candidate can be tried.
	const flags = 0x8
	n, _, _ := procMultiByteToWideChar.Call(uintptr(cp), flags,
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, 0)
	if n == 0 {
		return "", false
	}
	buf := make([]uint16, n)
	got, _, _ := procMultiByteToWideChar.Call(uintptr(cp), flags,
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)),
		uintptr(unsafe.Pointer(&buf[0])), n)
	if got == 0 {
		return "", false
	}
	return string(utf16.Decode(buf[:got])), true
}
