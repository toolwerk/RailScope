package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Self-update: a new version can be dropped next to the running program as
// RailScope.new.exe (Windows allows renaming a running exe, not overwriting it).

func newExe() string {
	exe, _ := os.Executable()
	return strings.TrimSuffix(exe, filepath.Ext(exe)) + ".new.exe"
}

// cleanupOld removes the previous version left behind by an update.
func cleanupOld() {
	exe, _ := os.Executable()
	for i := 0; i < 10; i++ {
		if err := os.Remove(exe + ".old"); err == nil || os.IsNotExist(err) {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func updateAvailable() bool { _, err := os.Stat(newExe()); return err == nil }

// applyUpdate swaps in the new exe and starts it; the caller must exit afterwards.
func applyUpdate(args ...string) error {
	exe, _ := os.Executable()
	os.Remove(exe + ".old")
	if err := os.Rename(exe, exe+".old"); err != nil {
		return err
	}
	if err := os.Rename(newExe(), exe); err != nil {
		os.Rename(exe+".old", exe)
		return err
	}
	return exec.Command(exe, args...).Start()
}
