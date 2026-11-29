//go:build windows

package winapi

import (
	"fmt"
	"image"
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	gdi32                   = syscall.NewLazyDLL("gdi32.dll")
	pGetAsyncKeyState       = user32.NewProc("GetAsyncKeyState")
	pGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	pGetDC                  = user32.NewProc("GetDC")
	pReleaseDC              = user32.NewProc("ReleaseDC")
	pSetProcessDPIAware     = user32.NewProc("SetProcessDPIAware")
	pPrintWindow            = user32.NewProc("PrintWindow")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pGetDIBits              = gdi32.NewProc("GetDIBits")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
)

// Init makes the process DPI aware so screenshots have the real resolution.
func Init() { pSetProcessDPIAware.Call() }

// KeyDown reports whether the virtual key is currently held down (any window has focus).
func KeyDown(vk int) bool {
	r, _, _ := pGetAsyncKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

// Screenshot captures the whole virtual desktop (all monitors).
func Screenshot() (*image.RGBA, error) {
	m := func(i int) int { r, _, _ := pGetSystemMetrics.Call(uintptr(i)); return int(int32(r)) }
	return capture(m(76), m(77), m(78), m(79))
}

func capture(x, y, w, h int) (*image.RGBA, error) {
	return captureFrom(0, x, y, w, h)
}

// captureFrom copies a w x h area: from the screen (win == 0, at x, y) or the content of a window drawn by the window
// itself (PrintWindow with PW_RENDERFULLCONTENT) – then windows lying on top of it do not appear in the picture.
func captureFrom(win uintptr, x, y, w, h int) (*image.RGBA, error) {
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("no screen")
	}
	sdc, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, sdc)
	mdc, _, _ := pCreateCompatibleDC.Call(sdc)
	defer pDeleteDC.Call(mdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(sdc, uintptr(w), uintptr(h))
	defer pDeleteObject.Call(bmp)
	old, _, _ := pSelectObject.Call(mdc, bmp)
	var ok uintptr
	var err error
	if win != 0 {
		ok, _, err = pPrintWindow.Call(win, mdc, 1|2) // PW_CLIENTONLY | PW_RENDERFULLCONTENT
	} else {
		const srccopy = 0x00CC0020
		ok, _, err = pBitBlt.Call(mdc, 0, 0, uintptr(w), uintptr(h), sdc, uintptr(x), uintptr(y), srccopy)
	}
	pSelectObject.Call(mdc, old)
	if ok == 0 {
		return nil, fmt.Errorf("capture: %v", err)
	}
	type bitmapInfoHeader struct {
		Size                          uint32
		Width, Height                 int32
		Planes, BitCount              uint16
		Compression, SizeImage        uint32
		XPels, YPels, ClrUsed, ClrImp int32
	}
	bi := bitmapInfoHeader{Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Sizeof(bi))
	buf := make([]byte, w*h*4)
	r, _, err := pGetDIBits.Call(mdc, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), 0)
	if r == 0 {
		return nil, fmt.Errorf("GetDIBits: %v", err)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ { // BGRA -> RGBA
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = buf[i*4+2], buf[i*4+1], buf[i*4], 255
	}
	return img, nil
}

// OpenBrowser opens the URL in the default browser.
func OpenBrowser(url string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}
