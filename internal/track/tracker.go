// Package track turns raw simulator positions into what the map shows:
// a stable direction of travel and the estimated position of the train front.
package track

import (
	"math"
	"sync"

	"railscope/internal/sim"
)

// View is State plus derived values.
type View struct {
	sim.State
	MidLat   float64  `json:"mlat"` // position as reported by the simulator
	MidLon   float64  `json:"mlon"`
	Heading  *float64 `json:"hdg"` // direction of travel, degrees from north
	FrontOff float64  `json:"off"` // metres the front is ahead of the reported position
}

// Tracker keeps the direction over a minimum travelled distance, because the
// coordinates simulators deliver jitter by some decimetres.
type Tracker struct {
	mu         sync.Mutex
	MinMove    float64 // metres between direction updates
	FrontOff   float64
	aLat, aLon float64
	hdg        *float64
}

func New(frontOffset float64) *Tracker { return &Tracker{MinMove: 12, FrontOff: frontOffset} }

func (t *Tracker) SetFrontOffset(m float64) { t.mu.Lock(); t.FrontOff = m; t.mu.Unlock() }

func (t *Tracker) FrontOffset() float64 { t.mu.Lock(); defer t.mu.Unlock(); return t.FrontOff }

func (t *Tracker) Update(s sim.State) View {
	t.mu.Lock()
	defer t.mu.Unlock()
	v := View{State: s, MidLat: s.Lat, MidLon: s.Lon, FrontOff: t.FrontOff}
	if !s.OK {
		return v
	}
	ky := 111320.0
	kx := ky * math.Cos(s.Lat*math.Pi/180)
	if t.aLat == 0 && t.aLon == 0 {
		t.aLat, t.aLon = s.Lat, s.Lon
	}
	dy, dx := (s.Lat-t.aLat)*ky, (s.Lon-t.aLon)*kx
	if d := math.Hypot(dx, dy); d > t.MinMove {
		if d < 200 { // a jump of more than 200 m is a new session / teleport, not a direction
			h := math.Atan2(dx, dy)
			t.hdg = &h
		}
		t.aLat, t.aLon = s.Lat, s.Lon
	}
	if s.Heading != nil && t.hdg == nil {
		h := *s.Heading * math.Pi / 180
		t.hdg = &h
	}
	if t.hdg != nil {
		deg := math.Round(*t.hdg*1800/math.Pi) / 10
		v.Heading = &deg
		v.Lat = s.Lat + t.FrontOff*math.Cos(*t.hdg)/ky
		v.Lon = s.Lon + t.FrontOff*math.Sin(*t.hdg)/kx
	}
	return v
}
