// Package tsw is the Train Sim World adapter (HTTP API, game started with -HTTPAPI).
// EXPERIMENTAL – not tested with a running game yet. The API key is read from
// Documents\My Games\TrainSimWorld<N>\Saved\Config\CommAPIKey.txt.
// Paths of the values can be overridden in config.json simOptions:
//
//	"lat": "/get/DriverAid.PlayerInfo"  (JSON answer is searched for latitude/longitude)
//	"speed": "/get/CurrentDrivableActor.Function.HUD_GetSpeed"  (m/s)
package tsw

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"railscope/internal/sim"
)

type TSW struct {
	base, key string
	opts      map[string]string
	client    *http.Client
}

func init() { sim.Register("tsw", New) }

func New(opts map[string]string) (sim.Simulator, error) {
	t := &TSW{base: "http://127.0.0.1:31270", opts: opts, client: &http.Client{Timeout: 2 * time.Second}}
	if v := opts["url"]; v != "" {
		t.base = strings.TrimRight(v, "/")
	}
	t.key = opts["key"]
	return t, nil
}

func (t *TSW) ID() string { return "tsw" }

func (t *TSW) Connect() error {
	if t.key != "" {
		return nil
	}
	home, _ := os.UserHomeDir()
	files, _ := filepath.Glob(filepath.Join(home, "Documents", "My Games", "TrainSimWorld*", "Saved", "Config", "CommAPIKey.txt"))
	sort.Strings(files) // highest version last
	if len(files) == 0 {
		return errors.New("CommAPIKey.txt not found – start Train Sim World once with -HTTPAPI")
	}
	b, err := os.ReadFile(files[len(files)-1])
	if err != nil {
		return err
	}
	t.key = strings.TrimSpace(string(b))
	return nil
}

func (t *TSW) Close() {}

func (t *TSW) call(method, path string) (map[string]any, error) {
	req, _ := http.NewRequest(method, t.base+path, nil)
	req.Header.Set("DTGCommKey", t.key)
	r, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	return m, nil
}

// findNum searches a JSON tree for the first number under a key containing name.
func findNum(v any, name string) (float64, bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			if f, ok := c.(float64); ok && strings.Contains(strings.ToLower(k), name) {
				return f, true
			}
		}
		for _, c := range x {
			if f, ok := findNum(c, name); ok {
				return f, true
			}
		}
	case []any:
		for _, c := range x {
			if f, ok := findNum(c, name); ok {
				return f, true
			}
		}
	}
	return 0, false
}

func (t *TSW) opt(k, def string) string {
	if v := t.opts[k]; v != "" {
		return v
	}
	return def
}

func (t *TSW) State() (sim.State, error) {
	if err := t.Connect(); err != nil {
		return sim.State{}, err
	}
	m, err := t.call("GET", t.opt("lat", "/get/DriverAid.PlayerInfo"))
	if err != nil {
		return sim.State{}, err
	}
	s := sim.State{Loco: "Train Sim World"}
	lat, ok1 := findNum(m, "latitude")
	lon, ok2 := findNum(m, "longitude")
	s.Lat, s.Lon, s.OK = lat, lon, ok1 && ok2
	if sp, err := t.call("GET", t.opt("speed", "/get/CurrentDrivableActor.Function.HUD_GetSpeed")); err == nil {
		if v, ok := findNum(sp, "speed"); ok {
			k := math.Abs(v) * 3.6
			s.SpeedKmh = &k
		}
	}
	return s, nil
}

// Controls lists the child nodes of the current formation's first vehicle.
func (t *TSW) Controls() ([]sim.Control, error) {
	if err := t.Connect(); err != nil {
		return nil, err
	}
	m, err := t.call("GET", "/list/CurrentDrivableActor")
	if err != nil {
		return nil, err
	}
	var out []sim.Control
	if nodes, ok := m["Nodes"].([]any); ok {
		for i, n := range nodes {
			if nm, ok := n.(map[string]any); ok {
				name, _ := nm["Name"].(string)
				out = append(out, sim.Control{Index: i, Name: name, Min: 0, Max: 1})
			}
		}
	}
	return out, nil
}

func (t *TSW) SetControl(name string, v float64) error {
	if err := t.Connect(); err != nil {
		return err
	}
	_, err := t.call("PATCH", fmt.Sprintf("/set/CurrentDrivableActor/%s.InputValue?Value=%g", name, v))
	return err
}
