//go:build windows

package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	trayCallback  = 0x8001 // WM_APP + 1
	wmClose       = 0x0010
	wmDestroy     = 0x0002
	wmContextMenu = 0x007b
	wmRButtonUp   = 0x0205
	wmNull        = 0
	nimAdd        = 0
	nimDelete     = 2
	nimSetVersion = 4
	nifMessage    = 1
	nifIcon       = 2
	nifTip        = 4
	nifShowTip    = 0x80
	trayQuit      = 1
)

var (
	trayUser          = syscall.NewLazyDLL("user32.dll")
	trayShell         = syscall.NewLazyDLL("shell32.dll")
	trayKernel        = syscall.NewLazyDLL("kernel32.dll")
	trayNotify        = trayShell.NewProc("Shell_NotifyIconW")
	trayDefWindow     = trayUser.NewProc("DefWindowProcW")
	trayDestroyWindow = trayUser.NewProc("DestroyWindow")
	trayPostMessage   = trayUser.NewProc("PostMessageW")
)

type trayPoint struct{ X, Y int32 }
type trayMessage struct {
	HWND           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             trayPoint
	Private        uint32
}
type trayWindowClass struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	SmallIcon                          uintptr
}
type trayNotifyData struct {
	Size                uint32
	HWND                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}

func trayUTF16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func trayQuitLabel() string {
	lang, _, _ := trayKernel.NewProc("GetUserDefaultUILanguage").Call()
	switch lang & 0x3ff {
	case 0x0c:
		return "Quitter BB2 Live Sync"
	case 0x10:
		return "Esci da BB2 Live Sync"
	case 0x0a:
		return "Salir de BB2 Live Sync"
	default:
		return "Quit BB2 Live Sync"
	}
}

// The ICO contains one uncompressed 32-bit image. CreateIconFromResourceEx
// takes the image resource, not the ICO directory. Fall back to the system icon.
func trayLoadIcon() (uintptr, bool) {
	b, err := assets.ReadFile("assets/tray.ico")
	if err == nil && len(b) >= 22 && binary.LittleEndian.Uint16(b[2:4]) == 1 {
		n := uint64(binary.LittleEndian.Uint32(b[14:18]))
		off := uint64(binary.LittleEndian.Uint32(b[18:22]))
		if n > 0 && off >= 22 && off+n <= uint64(len(b)) {
			// The ICO directory is 22 bytes, so copy to DWORD-aligned storage.
			resource := append([]byte(nil), b[off:off+n]...)
			icon, _, _ := trayUser.NewProc("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&resource[0])), uintptr(n), 1, 0x00030000, 0, 0, 0)
			runtime.KeepAlive(resource)
			if icon != 0 {
				return icon, true
			}
		}
	}
	icon, _, _ := trayUser.NewProc("LoadIconW").Call(0, 32512) // IDI_APPLICATION (shared)
	return icon, false
}

func trayMenu(hwnd uintptr, x, y int32, cancel context.CancelFunc) {
	menu, _, _ := trayUser.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer trayUser.NewProc("DestroyMenu").Call(menu)
	appendMenu := trayUser.NewProc("AppendMenuW")
	appendMenu.Call(menu, 0x3, 0, uintptr(unsafe.Pointer(trayUTF16("BB2 Live Sync")))) // disabled heading
	appendMenu.Call(menu, 0x800, 0, 0)                                                 // separator
	ok, _, _ := appendMenu.Call(menu, 0, trayQuit, uintptr(unsafe.Pointer(trayUTF16(trayQuitLabel()))))
	if ok == 0 {
		return
	}
	trayUser.NewProc("SetForegroundWindow").Call(hwnd)
	// TPM_RETURNCMD | TPM_NONOTIFY | TPM_RIGHTBUTTON.
	cmd, _, _ := trayUser.NewProc("TrackPopupMenu").Call(menu, 0x100|0x80|2, uintptr(x), uintptr(y), 0, hwnd, 0)
	trayPostMessage.Call(hwnd, wmNull, 0, 0)
	if cmd == trayQuit {
		cancel()
	}
}

// A hidden top-level window receives tray callbacks and TaskbarCreated after
// Explorer restarts. All window operations run on a single locked OS thread.
func startTray(cancel context.CancelFunc, logger *log.Logger) func() {
	ready := make(chan uintptr, 1)
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		fail := func(msg string) { logger.Print("Tray: ", msg); ready <- 0 }
		icon, owned := trayLoadIcon()
		if icon == 0 {
			fail("icon unavailable")
			return
		}
		if owned {
			defer trayUser.NewProc("DestroyIcon").Call(icon)
		}
		instance, _, _ := trayKernel.NewProc("GetModuleHandleW").Call(0)
		taskbar, _, _ := trayUser.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(trayUTF16("TaskbarCreated"))))
		className := trayUTF16("BB2LiveSyncTrayWindow")
		var data trayNotifyData
		added, v4, menuOpen := false, false, false
		add := func(hwnd uintptr) bool {
			data = trayNotifyData{Size: uint32(unsafe.Sizeof(trayNotifyData{})), HWND: hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip | nifShowTip, Callback: trayCallback, Icon: icon}
			copy(data.Tip[:], syscall.StringToUTF16("BB2 Live Sync"))
			ok, _, _ := trayNotify.Call(nimAdd, uintptr(unsafe.Pointer(&data)))
			added = ok != 0
			v4 = false
			if added {
				data.Version = 4
				ok, _, _ = trayNotify.Call(nimSetVersion, uintptr(unsafe.Pointer(&data)))
				v4 = ok != 0
			}
			return added
		}
		remove := func() {
			if added {
				trayNotify.Call(nimDelete, uintptr(unsafe.Pointer(&data)))
				added = false
			}
		}
		wndProc := syscall.NewCallback(func(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
			switch {
			case taskbar != 0 && uintptr(msg) == taskbar:
				added = false
				if !add(hwnd) {
					logger.Print("Tray: could not restore icon after Explorer restart")
				}
				return 0
			case msg == trayCallback:
				event := uint32(lparam & 0xffff)
				if (!v4 && (event == wmRButtonUp || event == wmContextMenu)) || (v4 && event == wmContextMenu) {
					if menuOpen {
						return 0
					}
					menuOpen = true
					var pt trayPoint
					if v4 {
						pt.X = int32(int16(wparam & 0xffff))
						pt.Y = int32(int16((wparam >> 16) & 0xffff))
					} else {
						trayUser.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
					}
					trayMenu(hwnd, pt.X, pt.Y, cancel)
					menuOpen = false
				}
				return 0
			case msg == wmClose:
				if menuOpen {
					trayUser.NewProc("EndMenu").Call()
				}
				remove()
				trayDestroyWindow.Call(hwnd)
				return 0
			case msg == wmDestroy:
				remove()
				trayUser.NewProc("PostQuitMessage").Call(0)
				return 0
			}
			result, _, _ := trayDefWindow.Call(hwnd, uintptr(msg), wparam, lparam)
			return result
		})
		wc := trayWindowClass{Size: uint32(unsafe.Sizeof(trayWindowClass{})), WndProc: wndProc, Instance: instance, ClassName: className}
		atom, _, err := trayUser.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 {
			fail(fmt.Sprintf("RegisterClassExW: %v", err))
			return
		}
		defer trayUser.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(className)), instance)
		hwnd, _, err := trayUser.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(trayUTF16("BB2 Live Sync"))), 0, 0, 0, 0, 0, 0, 0, instance, 0)
		if hwnd == 0 {
			fail(fmt.Sprintf("CreateWindowExW: %v", err))
			return
		}
		defer func() { remove(); trayDestroyWindow.Call(hwnd) }()
		if !add(hwnd) {
			logger.Print("Tray: Shell_NotifyIconW failed; Stop-LiveSync.bat remains available")
		}
		ready <- hwnd
		var m trayMessage
		for {
			r, _, _ := trayUser.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			trayUser.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
			trayUser.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	hwnd := <-ready
	return func() {
		if hwnd != 0 {
			trayPostMessage.Call(hwnd, wmClose, 0, 0)
		}
		<-done
	}
}
