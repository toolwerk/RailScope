// Package demo is a simulator without a game: a small physics model of a train
// on one line of the route (axis.geojson). It has the usual levers (Regulator,
// TrainBrakeControl, Reverser), so the map and the driving automation can be
// tried and tested without Train Simulator.
package demo

import (
	"fmt"
	"math"
	"sync"
	"time"

	"railscope/internal/route"
	"railscope/internal/sim"
)

type Demo struct {
	mu       sync.Mutex
	line     *route.Line
	km       float64
	v        float64 // m/s, signed along increasing km
	throttle float64 // 0..1
	brake    float64 // 0..1
	reverser float64 // -1, 0, 1
	auto     bool    // no driver: cruise back and forth at 60 km/h
	last     time.Time
	start    time.Time
}

func init() { sim.Register("demo", New) }

// New: opts["route"] = route folder, opts["line"] = line id (default: first), opts["auto"] = "0" to stand still.
func New(opts map[string]string) (sim.Simulator, error) {
	r, err := route.Load(opts["route"])
	if err != nil {
		return nil, fmt.Errorf("demo needs a route with axis.geojson: %v", err)
	}
	id := opts["line"]
	if id == "" {
		id = r.LineIDs()[0]
	}
	l := r.Lines[id]
	if l == nil || len(l.Km) < 2 {
		return nil, fmt.Errorf("line %q not in route", id)
	}
	d := &Demo{line: l, km: l.Km[0] + 0.3, reverser: 1, auto: opts["auto"] != "0", start: time.Now()}
	return d, nil
}

func (d *Demo) ID() string     { return "demo" }
func (d *Demo) Connect() error { return nil }
func (d *Demo) Close()         {}

func (d *Demo) step() {
	now := time.Now()
	if d.last.IsZero() {
		d.last = now
		return
	}
	dt := now.Sub(d.last).Seconds()
	d.last = now
	if d.auto {
		target := 60 / 3.6 * d.reverser
		d.v += math.Max(-0.6*dt, math.Min(0.6*dt, target-d.v))
	} else {
		a := 0.9*d.throttle*d.reverser - 1.2*d.brake*sign(d.v) - 0.02*sign(d.v)
		nv := d.v + a*dt
		if d.v != 0 && sign(nv) != sign(d.v) && d.brake > 0 { // brakes stop, they do not reverse
			nv = 0
		}
		if math.Abs(nv) < 0.05 && d.throttle == 0 {
			nv = 0
		}
		d.v = math.Max(-40, math.Min(40, nv))
	}
	d.km += d.v * dt / 1000
	lo, hi := d.line.Km[0], d.line.Km[len(d.line.Km)-1]
	if d.km < lo || d.km > hi { // end of line: buffer stop
		d.km = math.Max(lo, math.Min(hi, d.km))
		d.v = 0
		if d.auto {
			d.reverser = -d.reverser
		}
	}
}

func sign(x float64) float64 {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}

func (d *Demo) State() (sim.State, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.step()
	p, _ := d.line.At(d.km)
	v := math.Abs(d.v) * 3.6
	t0 := 7*3600 + int(time.Since(d.start).Seconds())
	return sim.State{OK: true, Lat: p.Lat, Lon: p.Lon, SpeedKmh: &v, GameTime: fmt.Sprintf("%02d:%02d:%02d", t0/3600%24, t0/60%60, t0%60),
		Loco: "RailScope / Demo / Demo train"}, nil
}

func (d *Demo) Controls() ([]sim.Control, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return []sim.Control{
		{Index: 0, Name: "SpeedometerKPH", Min: 0, Max: 160, Value: math.Abs(d.v) * 3.6},
		{Index: 1, Name: "Regulator", Min: 0, Max: 1, Value: d.throttle},
		{Index: 2, Name: "TrainBrakeControl", Min: 0, Max: 1, Value: d.brake},
		{Index: 3, Name: "Reverser", Min: -1, Max: 1, Value: d.reverser},
	}, nil
}

func (d *Demo) SetControl(name string, v float64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.auto = false // somebody drives
	switch name {
	case "Regulator":
		d.throttle = math.Max(0, math.Min(1, v))
	case "TrainBrakeControl":
		d.brake = math.Max(0, math.Min(1, v))
	case "Reverser":
		d.reverser = math.Max(-1, math.Min(1, math.Round(v)))
	default:
		return fmt.Errorf("control %q not available", name)
	}
	return nil
}
