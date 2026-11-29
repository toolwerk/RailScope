// Package drive moves the player train to a chainage on a line, using only the
// simulator-neutral interface (levers found by their usual names).
package drive

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"railscope/internal/route"
	"railscope/internal/sim"
)

// Levers holds the control names used for a loco. Empty fields are detected.
type Levers struct {
	Throttle string `json:"throttle"` // 0..max, or combined throttle/brake (min < 0)
	Brake    string `json:"brake"`    // 0..max
	Reverser string `json:"reverser"` // -1 back, 1 forward
	Combined bool   `json:"combined"` // Throttle is a combined lever
}

var (
	// Many locos (e.g. the DB BR 648) have "virtual" input levers that their script copies
	// onto the real ones every frame; writing the real lever is then overwritten at once.
	// So the input levers come first.
	throttleNames = []string{"VirtualThrottle", "ThrottleAndBrake", "ThrottleBrake", "Regulator", "Throttle", "SimpleThrottle"}
	brakeNames    = []string{"VirtualBrake", "TrainBrakeControl", "TrainBrake", "AutomaticBrake", "SimpleBrake"}
	revNames      = []string{"UserVirtualReverser", "VirtualReverser", "Reverser", "SimpleReverser"}
	releaseNames  = []string{"EngineBrakeControl", "VirtualEngineBrakeControl", "HandBrake", "Handbrake", "DynamicBrake"}
)

func find(ctrls []sim.Control, want string, cands []string) *sim.Control {
	for _, n := range append([]string{want}, cands...) {
		if n == "" {
			continue
		}
		for i := range ctrls {
			if strings.EqualFold(ctrls[i].Name, n) {
				return &ctrls[i]
			}
		}
	}
	return nil
}

// Status is shown in the user interface and written into job results.
type Status struct {
	Active    bool    `json:"active"`
	Phase     string  `json:"phase"` // start, driving, braking, reversing, stopped, error
	Line      string  `json:"line"`
	TargetKm  float64 `json:"targetKm"`
	Km        float64 `json:"km"`        // chainage of the train front
	Remaining float64 `json:"remaining"` // metres
	Kmh       float64 `json:"kmh"`
	Error     string  `json:"error,omitempty"`
	Levers    Levers  `json:"levers"`
}

type Driver struct {
	Sim   sim.Simulator
	Route *route.Route
	Fixed Levers // from the config; empty fields are detected
	// FrontOffset returns the metres from the reported position to the train front.
	FrontOffset func() float64

	mu     sync.Mutex
	st     Status
	cancel context.CancelFunc
}

func (d *Driver) Status() Status      { d.mu.Lock(); defer d.mu.Unlock(); return d.st }
func (d *Driver) set(f func(*Status)) { d.mu.Lock(); f(&d.st); d.mu.Unlock() }

// Stop aborts a running drive and applies the brake.
func (d *Driver) Stop() {
	d.mu.Lock()
	c := d.cancel
	d.mu.Unlock()
	if c != nil {
		c()
	}
	// brake in any case – also when no drive is running (e.g. after an error)
	if x, err := d.levers(false); err == nil {
		x.braking(1)
	}
}

type ctl struct {
	sim sim.Simulator
	lv  Levers
	thr *sim.Control
	brk *sim.Control
	rev *sim.Control
}

func (c *ctl) power(p float64) { // 0..1
	if c.lv.Combined {
		c.sim.SetControl(c.thr.Name, p*c.thr.Max)
	} else {
		c.sim.SetControl(c.thr.Name, c.thr.Min+p*(c.thr.Max-c.thr.Min))
	}
	if c.brk != nil {
		c.sim.SetControl(c.brk.Name, c.brk.Min)
	}
}

func (c *ctl) braking(b float64) { // 0..1
	if c.lv.Combined {
		c.sim.SetControl(c.thr.Name, -b*math.Abs(c.thr.Min))
	} else {
		c.sim.SetControl(c.thr.Name, c.thr.Min)
	}
	if c.brk != nil { // the air brake as well: dynamic brakes fade at low speed
		c.sim.SetControl(c.brk.Name, c.brk.Min+b*(c.brk.Max-c.brk.Min))
	}
}

func (c *ctl) reverse(dir float64) {
	if c.rev != nil {
		v := c.rev.Max
		if dir < 0 {
			v = c.rev.Min
		}
		c.sim.SetControl(c.rev.Name, v)
	}
}

func (d *Driver) levers(release bool) (*ctl, error) {
	ctrls, err := d.Sim.Controls()
	if err != nil {
		return nil, err
	}
	c := &ctl{sim: d.Sim, lv: d.Fixed}
	c.thr = find(ctrls, d.Fixed.Throttle, throttleNames)
	c.brk = find(ctrls, d.Fixed.Brake, brakeNames)
	c.rev = find(ctrls, d.Fixed.Reverser, revNames)
	if c.thr == nil {
		var names []string
		for _, x := range ctrls {
			names = append(names, x.Name)
		}
		return nil, fmt.Errorf("no throttle found; controls of this loco: %s", strings.Join(names, ", "))
	}
	c.lv.Throttle = c.thr.Name
	if c.thr.Min < 0 || strings.Contains(strings.ToLower(c.thr.Name), "brake") {
		c.lv.Combined = true
	}
	if c.brk != nil {
		c.lv.Brake = c.brk.Name
	}
	if c.rev != nil {
		c.lv.Reverser = c.rev.Name
	}
	for _, n := range releaseNames { // release loco brake and handbrake
		if !release {
			break
		}
		if x := find(ctrls, n, nil); x != nil {
			d.Sim.SetControl(x.Name, x.Min)
		}
	}
	return c, nil
}

// position of the train front on the line (chainage) and speed
func (d *Driver) where(l *route.Line, moveDir float64) (km, kmh float64, ok bool) {
	s, err := d.Sim.State()
	if err != nil || !s.OK {
		return 0, 0, false
	}
	k, dist := l.Project(route.LL{Lat: s.Lat, Lon: s.Lon})
	if dist > 60 {
		return 0, 0, false
	}
	if s.SpeedKmh != nil {
		kmh = *s.SpeedKmh
	}
	off := 0.0
	if d.FrontOffset != nil {
		off = d.FrontOffset()
	}
	return k + moveDir*off/1000, kmh, true
}

// DriveTo drives the train front to km on line (line "" = nearest line) with at most vmax km/h.
// It blocks until the train stands at the target, the context is cancelled or an error occurs.
func (d *Driver) DriveTo(ctx context.Context, lineID string, km, vmax float64) error {
	d.mu.Lock()
	if d.st.Active {
		d.mu.Unlock()
		return errors.New("already driving")
	}
	ctx, cancel := context.WithCancel(ctx)
	d.cancel = cancel
	d.st = Status{Active: true, Phase: "start", Line: lineID, TargetKm: km}
	d.mu.Unlock()
	err := d.drive(ctx, lineID, km, vmax)
	cancel()
	d.set(func(s *Status) {
		s.Active = false
		if err != nil {
			s.Phase, s.Error = "error", err.Error()
		} else {
			s.Phase = "stopped"
		}
	})
	return err
}

func (d *Driver) drive(ctx context.Context, lineID string, target, vmax float64) error {
	if d.Route == nil {
		return errors.New("no route loaded")
	}
	if vmax <= 0 {
		vmax = 40
	}
	s, err := d.Sim.State()
	if err != nil || !s.OK {
		return errors.New("no position from the simulator")
	}
	here := route.LL{Lat: s.Lat, Lon: s.Lon}
	cur, _, curDist := d.Route.Nearest(here)
	var l *route.Line
	if lineID == "" {
		if cur == nil || curDist > 60 {
			return errors.New("the train is not on a known line")
		}
		l = cur
	} else if l = d.Route.Lines[lineID]; l == nil {
		return fmt.Errorf("unknown line %q", lineID)
	}
	if _, err := l.At(target); err != nil {
		return err
	}
	c, err := d.levers(true)
	if err != nil {
		return err
	}
	defer c.braking(1) // whatever happens: the train stops
	d.set(func(s *Status) { s.Line, s.Levers = l.ID, c.lv })
	k0, _, ok := d.where(l, 0)
	if !ok {
		// the target is on another line: first drive to where the two lines meet
		if cur == nil || curDist > 60 || cur == l {
			return errors.New("the train is not on line " + l.ID)
		}
		ck, err := connection(cur, l)
		if err != nil {
			return err
		}
		d.set(func(s *Status) { s.Phase = "junction"; s.Line, s.TargetKm = cur.ID, ck })
		if err := d.drive(ctx, cur.ID, ck, vmax); err != nil {
			return err
		}
		d.set(func(s *Status) { s.Phase = "start"; s.Line, s.TargetKm = l.ID, target })
		if k0, _, ok = d.where(l, 0); !ok {
			return fmt.Errorf("at the junction of %s and %s, but not on line %s (points set wrong?)", cur.ID, l.ID, l.ID)
		}
	}
	dir := 1.0 // direction of travel along the chainage
	if target < k0 {
		dir = -1
	}
	rev := 1.0 // reverser setting that moves us in dir; learnt from the first metres
	c.reverse(rev)

	const decel = 0.45 // m/s², comfortable service braking
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	lastKm, lastProgress := k0, time.Now()
	moved := 0.0
	for {
		select {
		case <-ctx.Done():
			return errors.New("stopped")
		case <-tick.C:
		}
		km, kmh, ok := d.where(l, dir)
		if !ok {
			return errors.New("lost the train position")
		}
		rem := (target - km) * 1000 * dir
		d.set(func(s *Status) { s.Km, s.Remaining, s.Kmh = km, rem, kmh })
		step := (km - lastKm) * 1000 * dir // metres in the wanted direction since the last tick
		lastKm = km
		moved += step
		if step > 0.2 {
			lastProgress = time.Now()
		}
		// moving the wrong way: stop, flip the reverser
		if moved < -8 {
			d.set(func(s *Status) { s.Phase = "reversing" })
			c.braking(1)
			for kmh > 0.5 {
				select {
				case <-ctx.Done():
					return errors.New("stopped")
				case <-time.After(300 * time.Millisecond):
				}
				_, kmh, _ = d.where(l, dir)
			}
			rev = -rev
			c.reverse(rev)
			moved = 0
			if k, _, ok := d.where(l, dir); ok {
				lastKm = k // the braking distance is not a new wrong-way movement
			}
			continue
		}
		if rem <= 1.0 {
			d.set(func(s *Status) { s.Phase = "braking" })
			c.braking(1)
			if kmh < 0.3 {
				return nil
			}
			continue
		}
		vt := math.Min(vmax, math.Sqrt(2*decel*math.Max(rem-2, 0))*3.6)
		if rem < 40 {
			vt = math.Min(vt, 12)
		}
		vt = math.Max(vt, 3) // creep
		switch e := vt - kmh; {
		case e > 1.5:
			d.set(func(s *Status) { s.Phase = "driving" })
			c.power(math.Min(1, 0.25+0.06*e))
		case e < -2:
			d.set(func(s *Status) { s.Phase = "braking" })
			c.braking(math.Min(1, 0.2+0.08*(-e)))
		default:
			d.set(func(s *Status) { s.Phase = "driving" })
			c.power(0.15) // hold speed
		}
		if time.Since(lastProgress) > 45*time.Second {
			return fmt.Errorf("the train does not move (signal at danger, brakes, wrong loco setup?) – %s", d.leverReport(c))
		}
	}
}

// leverReport lists the levers in use and the brake state, for error messages.
func (d *Driver) leverReport(c *ctl) string {
	ctrls, err := d.Sim.Controls()
	if err != nil {
		return err.Error()
	}
	var parts []string
	for _, x := range ctrls {
		n := strings.ToLower(x.Name)
		if x.Name == c.lv.Throttle || x.Name == c.lv.Brake || x.Name == c.lv.Reverser ||
			strings.Contains(n, "handbrake") || strings.Contains(n, "cylinder") || strings.Contains(n, "emergency") {
			parts = append(parts, fmt.Sprintf("%s=%.2f", x.Name, x.Value))
		}
	}
	return strings.Join(parts, ", ")
}

// connection returns the chainage on line a where line b is closest (one of a's ends).
func connection(a, b *route.Line) (float64, error) {
	best, bestKm := math.Inf(1), 0.0
	for _, km := range []float64{a.Km[0], a.Km[len(a.Km)-1]} {
		p, err := a.At(km)
		if err != nil {
			continue
		}
		if _, dist := b.Project(p); dist < best {
			best, bestKm = dist, km
		}
	}
	if best > 150 {
		return 0, fmt.Errorf("lines %s and %s do not meet", a.ID, b.ID)
	}
	// stop a little before the very end of the line
	if bestKm == a.Km[0] {
		bestKm += 0.05
	} else {
		bestKm -= 0.05
	}
	return bestKm, nil
}
