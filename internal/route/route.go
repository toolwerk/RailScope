// Package route knows the lines of a route with their chainage (km), read from
// axis.geojson: points along each line with the properties "line" and "km".
package route

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
)

type LL struct{ Lat, Lon float64 }

type Line struct {
	ID  string
	Pts []LL
	Km  []float64
}

type Route struct {
	Dir   string
	Lines map[string]*Line
}

func Load(dir string) (*Route, error) {
	b, err := os.ReadFile(filepath.Join(dir, "axis.geojson"))
	if err != nil {
		return nil, err
	}
	var fc struct {
		Features []struct {
			Properties struct {
				Line string   `json:"line"`
				Km   *float64 `json:"km"`
				S    float64  `json:"s"`
			} `json:"properties"`
			Geometry struct {
				Coordinates [2]float64 `json:"coordinates"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(b, &fc); err != nil {
		return nil, err
	}
	r := &Route{Dir: dir, Lines: map[string]*Line{}}
	for _, f := range fc.Features {
		id := f.Properties.Line
		if id == "" {
			id = "main"
		}
		km := f.Properties.S / 1000
		if f.Properties.Km != nil {
			km = *f.Properties.Km
		}
		l := r.Lines[id]
		if l == nil {
			l = &Line{ID: id}
			r.Lines[id] = l
		}
		l.Pts = append(l.Pts, LL{f.Geometry.Coordinates[1], f.Geometry.Coordinates[0]})
		l.Km = append(l.Km, km)
	}
	for _, l := range r.Lines { // order by chainage
		idx := make([]int, len(l.Km))
		for i := range idx {
			idx[i] = i
		}
		sort.SliceStable(idx, func(a, b int) bool { return l.Km[idx[a]] < l.Km[idx[b]] })
		p, k := make([]LL, len(idx)), make([]float64, len(idx))
		for i, j := range idx {
			p[i], k[i] = l.Pts[j], l.Km[j]
		}
		l.Pts, l.Km = p, k
	}
	return r, nil
}

func (r *Route) LineIDs() []string {
	var ids []string
	for id := range r.Lines {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// metres in a local plane around lat0
func xy(p LL, lat0 float64) (float64, float64) {
	return p.Lon * 111320 * math.Cos(lat0*math.Pi/180), p.Lat * 111320
}

// Project finds the nearest point of a line: chainage in km and lateral distance in m.
func (l *Line) Project(p LL) (km, dist float64) {
	best := math.Inf(1)
	px, py := xy(p, p.Lat)
	for i := 1; i < len(l.Pts); i++ {
		ax, ay := xy(l.Pts[i-1], p.Lat)
		bx, by := xy(l.Pts[i], p.Lat)
		dx, dy := bx-ax, by-ay
		L2 := dx*dx + dy*dy
		t := 0.0
		if L2 > 0 {
			t = math.Max(0, math.Min(1, ((px-ax)*dx+(py-ay)*dy)/L2))
		}
		d := math.Hypot(ax+t*dx-px, ay+t*dy-py)
		if d < best {
			best, km = d, l.Km[i-1]+t*(l.Km[i]-l.Km[i-1])
		}
	}
	return km, best
}

// At returns the position at a chainage.
func (l *Line) At(km float64) (LL, error) {
	if len(l.Km) < 2 || km < l.Km[0]-0.05 || km > l.Km[len(l.Km)-1]+0.05 {
		return LL{}, fmt.Errorf("km %.3f is outside line %s (%.3f–%.3f)", km, l.ID, l.Km[0], l.Km[len(l.Km)-1])
	}
	i := sort.SearchFloat64s(l.Km, km)
	if i <= 0 {
		return l.Pts[0], nil
	}
	if i >= len(l.Km) {
		return l.Pts[len(l.Pts)-1], nil
	}
	f := (km - l.Km[i-1]) / (l.Km[i] - l.Km[i-1])
	a, b := l.Pts[i-1], l.Pts[i]
	return LL{a.Lat + f*(b.Lat-a.Lat), a.Lon + f*(b.Lon-a.Lon)}, nil
}

// Nearest returns the line closest to p.
func (r *Route) Nearest(p LL) (line *Line, km, dist float64) {
	dist = math.Inf(1)
	for _, id := range r.LineIDs() {
		l := r.Lines[id]
		k, d := l.Project(p)
		if d < dist {
			line, km, dist = l, k, d
		}
	}
	return
}
