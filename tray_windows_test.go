//go:build windows && amd64

package main

import (
	"testing"
	"unsafe"
)

func TestTrayWin64ABI(t *testing.T) {
	var d trayNotifyData
	if unsafe.Sizeof(d) != 976 || unsafe.Offsetof(d.Icon) != 32 || unsafe.Offsetof(d.Tip) != 40 || unsafe.Offsetof(d.Version) != 816 || unsafe.Offsetof(d.BalloonIcon) != 968 {
		t.Fatal("NOTIFYICONDATAW layout mismatch")
	}
	if unsafe.Sizeof(trayWindowClass{}) != 80 || unsafe.Sizeof(trayMessage{}) != 48 {
		t.Fatal("Win64 window/message ABI mismatch")
	}
}

// Compile-time assertions also run during cross-compilation.
var (
	_ [976]byte = [unsafe.Sizeof(trayNotifyData{})]byte{}
	_ [80]byte  = [unsafe.Sizeof(trayWindowClass{})]byte{}
	_ [48]byte  = [unsafe.Sizeof(trayMessage{})]byte{}
	_ [816]byte = [unsafe.Offsetof(trayNotifyData{}.Version)]byte{}
)
