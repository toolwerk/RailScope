//go:build !windows

// Package winapi: non-Windows stubs so the program builds and runs (demo mode) for development.
package winapi

import (
	"errors"
	"image"
)

func Init()                            {}
func KeyDown(vk int) bool              { return false }
func Screenshot() (*image.RGBA, error) { return nil, errors.New("screenshots only on Windows") }
func OpenBrowser(url string) error     { return nil }

func MessageBox(title, text string, isErr bool) {}
func AppWindow(url, profileDir string, w, h int) (bool, error) {
	select {} // development: keep the server running
}
