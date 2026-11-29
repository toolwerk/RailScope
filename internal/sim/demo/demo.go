// Package demo is a simulator without a game: a train that runs back and forth
// along a route axis. Used for development and for trying RailScope out.
package demo

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"

	"railscope/internal/sim"
)

type Demo struct {
	mu    sync.Mutex
	pts   [][2]float64 // lon, lat
	cum   []float64    // metres along the axis
	pos   float64
	dir   float64
	speed float64 // km/h
	last  time.Time
	start time.Time
}

func init() { sim.Register("demo", New) }

// New: opts["route"] is a route folder containing axis.geojson (points along the line).
func New(opts map[string]string) (sim.Simulator, error) {
	d := &Demo{dir: 1, speed: 60, start: time.Now()}
	f, err := os.ReadFile(filepath.Join(opts["route"], "axis.geojson"))
	if err != nil {
		return nil, fmt.Errorf("demo needs a route with axis.geojson: %v", err)
	}
	var fc struct {
		Features []struct {
			Geometry struct {
				Coordinates [2]float64 `json:"coordinates"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(f, &fc); err != nil {
		return nil, err
	}
	for _, ft := range fc.Features {
		d.pts = append(d.pts, ft.Geometry.Coordinates)
	}
	if len(d.pts) < 2 {
		return nil, errors.New("axis too short")
	}
	d.cum = make([]float64, len(d.pts))
	for i := 1; i < len(d.pts); i++ {
		d.cum[i] = d.cum[i-1] + dist(d.pts[i-1], d.pts[i])
	}
	return d, nil
}

func dist(a, b [2]float64) float64 {
	ky := 111320.0
	kx := ky * math.Cos(a[1]*math.Pi/180)
	return math.Hypot((b[0]-a[0])*kx, (b[1]-a[1])*ky)
}

func (d *Demo) ID() string     { return "demo" }
func (d *Demo) Connect() error { return nil }
func (d *Demo) Close()         {}

func (d *Demo) step() {
	now := time.Now()
	if !d.last.IsZero() {
		d.pos += d.dir * d.speed / 3.6 * now.Sub(d.last).Seconds()
		end := d.cum[len(d.cum)-1]
		if d.pos > end {
			d.pos, d.dir = end, -1
		} else if d.pos < 0 {
			d.pos, d.dir = 0, 1
		}
	}
	d.last = now
}

func (d *Demo) at(s float64) (lon, lat float64) {
	for i := 1; i < len(d.cum); i++ {
		if d.cum[i] >= s {
			f := (s - d.cum[i-1]) / (d.cum[i] - d.cum[i-1])
			return d.pts[i-1][0] + f*(d.pts[i][0]-d.pts[i-1][0]), d.pts[i-1][1] + f*(d.pts[i][1]-d.pts[i-1][1])
		}
	}
	p := d.pts[len(d.pts)-1]
	return p[0], p[1]
}

func (d *Demo) State() (sim.State, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.step()
	lon, lat := d.at(d.pos)
	v := d.speed
	el := time.Since(d.start)
	t0 := 7*3600 + int(el.Seconds())
	return sim.State{OK: true, Lat: lat, Lon: lon, SpeedKmh: &v, GameTime: fmt.Sprintf("%02d:%02d:%02d", t0/3600%24, t0/60%60, t0%60),
		Loco: "RailScope / Demo / Demo train"}, nil
}

func (d *Demo) Controls() ([]sim.Control, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return []sim.Control{{Index: 0, Name: "SpeedometerKPH", Min: 0, Max: 160, Value: d.speed},
		{Index: 1, Name: "DemoSpeed", Min: 0, Max: 160, Value: d.speed}}, nil
}

func (d *Demo) SetControl(name string, v float64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if name != "DemoSpeed" {
		return fmt.Errorf("control %q not available", name)
	}
	d.speed = math.Max(0, math.Min(160, v))
	return nil
}
