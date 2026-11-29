// Package sim defines the simulator-neutral interface RailScope talks to.
// Every simulator (Train Simulator Classic, Train Sim World, a demo, ...) is an
// adapter in its own sub-package that implements Simulator and registers itself.
package sim

import (
	"fmt"
	"sort"
	"sync"
)

// State is one snapshot of the player train.
type State struct {
	OK       bool     `json:"ok"`       // false: no session running / no data
	Lat      float64  `json:"lat"`      // WGS84 position the simulator reports (usually the consist centre)
	Lon      float64  `json:"lon"`      //
	SpeedKmh *float64 `json:"kmh"`      // nil if the simulator/loco does not expose a speed
	Gradient float64  `json:"gradient"` // percent
	GameTime string   `json:"time"`     // hh:mm:ss in the simulation
	Loco     string   `json:"loco"`     // provider / product / vehicle, simulator specific
	Heading  *float64 `json:"heading"`  // degrees from north, only if the simulator provides it reliably
}

// Control is one lever, button or gauge of the current loco.
type Control struct {
	Index int     `json:"index"`
	Name  string  `json:"name"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Value float64 `json:"value"`
}

// Simulator is implemented by every adapter.
type Simulator interface {
	ID() string                                  // short id, e.g. "tsc"
	Connect() error                              // open the connection; may be called again after an error
	Close()                                      //
	State() (State, error)                       // current snapshot
	Controls() ([]Control, error)                // controls of the current loco
	SetControl(name string, value float64) error // move a lever / press a button
}

// Factory creates an adapter. opts are adapter specific settings from the config file.
type Factory func(opts map[string]string) (Simulator, error)

var (
	mu       sync.Mutex
	registry = map[string]Factory{}
)

// Register is called from the adapters' init functions.
func Register(id string, f Factory) {
	mu.Lock()
	defer mu.Unlock()
	registry[id] = f
}

// New creates the adapter with the given id.
func New(id string, opts map[string]string) (Simulator, error) {
	mu.Lock()
	f, ok := registry[id]
	mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("unknown simulator %q (available: %v)", id, Available())
	}
	return f(opts)
}

// Available lists the registered adapter ids.
func Available() []string {
	mu.Lock()
	defer mu.Unlock()
	var ids []string
	for id := range registry {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
