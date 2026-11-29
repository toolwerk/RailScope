//go:build windows

package winapi

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"unsafe"
)

var pMessageBox = user32.NewProc("MessageBoxW")

// MessageBox shows an error or info dialog (the program has no console window).
func MessageBox(title, text string, isErr bool) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	flags := uintptr(0x40) // MB_ICONINFORMATION
	if isErr {
		flags = 0x10 // MB_ICONERROR
	}
	pMessageBox.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), flags)
}

// browserApp finds Edge (part of every Windows 10/11) or Chrome for the app window.
func browserApp() string {
	var cands []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
		if d := os.Getenv(env); d != "" {
			cands = append(cands, filepath.Join(d, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(d, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	for _, c := range cands {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// AppWindow opens url in its own window without tabs or address bar (Edge/Chrome
// "app mode" with a private profile) and returns once the user closes it.
// ok=false: no suitable browser found, the url was opened in the default browser instead.
func AppWindow(url, profileDir string, w, h int) (ok bool, err error) {
	b := browserApp()
	if b == "" {
		return false, OpenBrowser(url)
	}
	cmd := exec.Command(b, "--app="+url, "--user-data-dir="+profileDir,
		"--window-size="+itoa(w)+","+itoa(h), "--no-first-run", "--no-default-browser-check",
		"--disable-features=Translate,msEdgeSidebarV2", "--disable-sync",
		"--disable-background-timer-throttling", "--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows")
	if err := cmd.Start(); err != nil {
		return false, OpenBrowser(url)
	}
	return true, cmd.Wait()
}

func itoa(i int) string { return strconv.Itoa(i) }
