//go:build windows

package winapi

import (
	"errors"
	"image"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	pEnumWindows         = user32.NewProc("EnumWindows")
	pGetWindowTextW      = user32.NewProc("GetWindowTextW")
	pIsWindowVisible     = user32.NewProc("IsWindowVisible")
	pGetWindowRect       = user32.NewProc("GetWindowRect")
	pGetClientRect       = user32.NewProc("GetClientRect")
	pClientToScreen      = user32.NewProc("ClientToScreen")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pShowWindow          = user32.NewProc("ShowWindow")
	pKeybdEvent          = user32.NewProc("keybd_event")
	pMapVirtualKey       = user32.NewProc("MapVirtualKeyW")
)

// FindWindow returns the first visible top-level window whose title starts with one of the prefixes.
func FindWindow(prefixes []string) uintptr {
	var found uintptr
	cb := syscall.NewCallback(func(h uintptr, _ uintptr) uintptr {
		if v, _, _ := pIsWindowVisible.Call(h); v == 0 {
			return 1
		}
		buf := make([]uint16, 256)
		n, _, _ := pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 256)
		t := syscall.UTF16ToString(buf[:n])
		for _, p := range prefixes {
			if p != "" && strings.HasPrefix(t, p) {
				found = h
				return 0
			}
		}
		return 1
	})
	pEnumWindows.Call(cb, 0)
	return found
}

// Activate brings the window to the front.
func Activate(h uintptr) {
	pShowWindow.Call(h, 9) // SW_RESTORE
	pSetForegroundWindow.Call(h)
	time.Sleep(150 * time.Millisecond)
}

// PressKey sends one key press (with optional shift) to the window in front.
func PressKey(vk int, shift bool) {
	sc := func(k int) uintptr { r, _, _ := pMapVirtualKey.Call(uintptr(k), 0); return r }
	if shift {
		pKeybdEvent.Call(0x10, sc(0x10), 0, 0)
	}
	pKeybdEvent.Call(uintptr(vk), sc(vk), 0, 0)
	time.Sleep(60 * time.Millisecond)
	pKeybdEvent.Call(uintptr(vk), sc(vk), 2, 0) // KEYEVENTF_KEYUP
	if shift {
		pKeybdEvent.Call(0x10, sc(0x10), 2, 0)
	}
}

// CaptureWindow captures the client area of a window (it must be visible on screen).
func CaptureWindow(h uintptr) (*image.RGBA, error) {
	if h == 0 {
		return nil, errors.New("window not found")
	}
	var rc struct{ L, T, R, B int32 }
	pGetClientRect.Call(h, uintptr(unsafe.Pointer(&rc)))
	pt := struct{ X, Y int32 }{}
	pClientToScreen.Call(h, uintptr(unsafe.Pointer(&pt)))
	return capture(int(pt.X), int(pt.Y), int(rc.R-rc.L), int(rc.B-rc.T))
}

// CaptureWindowContent photographs a window without the windows lying on top of it: it is made topmost for the
// moment of the capture (PrintWindow does not work for GPU-composited windows such as Edge).
func CaptureWindowContent(h uintptr) (*image.RGBA, error) {
	if h == 0 {
		return nil, errors.New("window not found")
	}
	const topmost, notopmost = ^uintptr(0), ^uintptr(1) // HWND_TOPMOST (-1), HWND_NOTOPMOST (-2)
	pSetWindowPos.Call(h, topmost, 0, 0, 0, 0, 0x0001|0x0002|0x0040) // SWP_NOSIZE | SWP_NOMOVE | SWP_SHOWWINDOW
	defer pSetWindowPos.Call(h, notopmost, 0, 0, 0, 0, 0x0001|0x0002|0x0010) // ... | SWP_NOACTIVATE
	time.Sleep(600 * time.Millisecond) // let the compositor redraw
	return CaptureWindow(h)
}

// Resize sets the outer size of a window (keeps its position).
func Resize(h uintptr, w, hgt int) {
	if h == 0 || w <= 0 || hgt <= 0 {
		return
	}
	pSetWindowPos.Call(h, 0, 0, 0, uintptr(w), uintptr(hgt), 0x0002|0x0004) // SWP_NOMOVE | SWP_NOZORDER
	time.Sleep(300 * time.Millisecond)
}
