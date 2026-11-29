//go:build windows

// Package tsc is the Train Simulator Classic adapter. It uses the RailDriver
// interface DLL that ships with the game (RailWorks\plugins\RailDriver64.dll).
package tsc

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"railscope/internal/sim"
	"railscope/internal/winapi"
)

// special controller indexes of the RailDriver interface
const (
	idLat, idLon, idFuel, idTunnel, idGradient, idHeading = 400, 401, 402, 403, 404, 405
	idHour, idMinute, idSecond                            = 406, 407, 408
	valCurrent, valMin, valMax                            = 0, 1, 2
)

type TSC struct {
	dllPath                                string
	mu                                     sync.Mutex
	dll                                    *syscall.LazyDLL
	pConnected, pValue, pSet, pList, pLoco *syscall.LazyProc
	names                                  []string
	listTime                               time.Time
}

func init() { sim.Register("tsc", New) }

// New: opts["dll"] may point to RailDriver64.dll; default: ..\plugins\RailDriver64.dll next to the exe's folder.
func New(opts map[string]string) (sim.Simulator, error) {
	p := opts["dll"]
	if p == "" {
		exe, _ := os.Executable()
		p = filepath.Join(filepath.Dir(filepath.Dir(exe)), "plugins", "RailDriver64.dll")
	}
	return &TSC{dllPath: p}, nil
}

func (t *TSC) ID() string { return "tsc" }

func (t *TSC) Connect() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.dll != nil {
		return nil
	}
	if _, err := os.Stat(t.dllPath); err != nil {
		return fmt.Errorf("RailDriver64.dll not found: %s", t.dllPath)
	}
	d := syscall.NewLazyDLL(t.dllPath)
	if err := d.Load(); err != nil {
		return err
	}
	t.dll = d
	t.pConnected = d.NewProc("SetRailDriverConnected")
	t.pValue = d.NewProc("GetControllerValue")
	t.pSet = d.NewProc("SetControllerValue")
	t.pList = d.NewProc("GetControllerList")
	t.pLoco = d.NewProc("GetLocoName")
	t.pConnected.Call(1)
	return nil
}

func (t *TSC) Close() {}

func (t *TSC) value(id, kind int) float64 {
	v, err := winapi.CallFloat(t.pValue, uintptr(id), uintptr(kind))
	if err != nil {
		return 0
	}
	return float64(v)
}

func (t *TSC) controlNames() []string {
	if time.Since(t.listTime) > 3*time.Second {
		r, _, _ := t.pList.Call()
		s := winapi.CString(r)
		t.names = nil
		if s != "" {
			t.names = strings.Split(s, "::")
		}
		t.listTime = time.Now()
	}
	return t.names
}

func (t *TSC) index(name string) int {
	for i, n := range t.controlNames() {
		if n == name {
			return i
		}
	}
	return -1
}

func (t *TSC) State() (sim.State, error) {
	if err := t.Connect(); err != nil {
		return sim.State{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	s := sim.State{Lat: t.value(idLat, valCurrent), Lon: t.value(idLon, valCurrent)}
	s.OK = s.Lat != 0 || s.Lon != 0
	s.Gradient = math.Round(t.value(idGradient, valCurrent)*100) / 100
	s.GameTime = fmt.Sprintf("%02d:%02d:%02d", int(t.value(idHour, 0)), int(t.value(idMinute, 0)), int(t.value(idSecond, 0)))
	r, _, _ := t.pLoco.Call()
	s.Loco = strings.ReplaceAll(winapi.CString(r), ".:.", " / ")
	if i := t.index("SpeedometerKPH"); i >= 0 {
		v := math.Abs(t.value(i, valCurrent))
		s.SpeedKmh = &v
	} else if i := t.index("SpeedometerMPH"); i >= 0 {
		v := math.Abs(t.value(i, valCurrent)) * 1.609344
		s.SpeedKmh = &v
	}
	return s, nil
}

func (t *TSC) Controls() ([]sim.Control, error) {
	if err := t.Connect(); err != nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []sim.Control
	for i, n := range t.controlNames() {
		out = append(out, sim.Control{Index: i, Name: n, Min: t.value(i, valMin), Max: t.value(i, valMax), Value: t.value(i, valCurrent)})
	}
	return out, nil
}

func (t *TSC) SetControl(name string, v float64) error {
	if err := t.Connect(); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	i := t.index(name)
	if i < 0 {
		return fmt.Errorf("control %q not available on this loco", name)
	}
	t.pSet.Call(uintptr(i), winapi.FloatArg(float32(v)))
	return nil
}
