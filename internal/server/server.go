// Package server is the local web server behind the RailScope user interface.
package server

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"railscope/i18n"
	"railscope/internal/drive"
	"railscope/internal/jobs"
	"railscope/internal/photos"
	"railscope/internal/reports"
	"railscope/internal/route"
	"railscope/internal/sim"
	"railscope/internal/track"
	"railscope/internal/winapi"
)

//go:embed web
var webFS embed.FS

// Config is stored as config.json next to RailScope.exe.
type Config struct {
	Sim         string            `json:"sim"`        // adapter id: tsc, demo, ...
	SimOptions  map[string]string `json:"simOptions"` // adapter specific
	Port        int               `json:"port"`
	Route       string            `json:"route"`       // folder name below routes\
	FrontOffset float64           `json:"frontOffset"` // metres
	Language    string            `json:"language"`    // "" = browser language
	Hotkeys     []int             `json:"hotkeys"`     // virtual key codes that create a report
	Levers      drive.Levers      `json:"levers"`      // lever names for the driving automation ("" = detect)
	Camera      *jobs.Camera      `json:"camera"`      // simulator window + camera keys (nil = adapter default)
}

func DefaultConfig() Config {
	return Config{Sim: "tsc", SimOptions: map[string]string{}, Port: 8765, Route: "wicklesgreuth-windsbach",
		FrontOffset: 21, Hotkeys: []int{0x13, 0x91}}
}

type Server struct {
	Base    string // folder of the exe: config.json, routes\, i18n\, data\
	cfgMu   sync.Mutex
	Cfg     Config
	Sim     sim.Simulator
	Tracker *track.Tracker
	Reports *reports.Store
	Route   *route.Route
	Driver  *drive.Driver
	Jobs    *jobs.Runner
	lastMu  sync.Mutex
	last    track.View
	// self-update (set by main)
	UpdateAvailable func() bool
	ApplyUpdate     func() error
	seenMu          sync.Mutex
	seen            time.Time // last request from the window
	bye             time.Time // window said goodbye (closed or reloading)
	uiMu            sync.Mutex
	ui              []map[string]any // view commands for the user interface (jobs, /api/ui)
}

// PushUI queues a view command for the user interface: view [lat, lon, zoom], base, compare, ratio,
// layers {name: on}, open [panel prefixes], follow, stop (stop name for the driving automation).
func (s *Server) PushUI(c map[string]any) {
	s.uiMu.Lock()
	s.ui = append(s.ui, c)
	s.uiMu.Unlock()
}

func (s *Server) popUI() []map[string]any {
	s.uiMu.Lock()
	defer s.uiMu.Unlock()
	c := s.ui
	s.ui = nil
	return c
}

// Idle reports whether the window has gone: it said goodbye and did not come back
// within a few seconds (a reload comes back at once), or it has not asked for anything for a minute.
func (s *Server) Idle() bool {
	s.seenMu.Lock()
	defer s.seenMu.Unlock()
	if s.seen.IsZero() {
		return false
	}
	if !s.bye.IsZero() && s.bye.After(s.seen) && time.Since(s.bye) > 4*time.Second {
		return true
	}
	return time.Since(s.seen) > 60*time.Second
}

func (s *Server) touch() { s.seenMu.Lock(); s.seen = time.Now(); s.seenMu.Unlock() }

func (s *Server) SaveConfig() error {
	s.cfgMu.Lock()
	defer s.cfgMu.Unlock()
	b, _ := json.MarshalIndent(s.Cfg, "", "  ")
	return os.WriteFile(filepath.Join(s.Base, "config.json"), b, 0o644)
}

// Poll reads the simulator once and remembers the result.
func (s *Server) Poll() track.View {
	st, err := s.Sim.State()
	if err != nil {
		st = sim.State{}
	}
	v := s.Tracker.Update(st)
	s.lastMu.Lock()
	s.last = v
	s.lastMu.Unlock()
	return v
}

// Report creates a report at the current train front, with a screenshot.
func (s *Server) Report(note string) (*reports.Report, error) {
	v := s.Poll()
	if !v.OK {
		return nil, nil
	}
	img, err := winapi.Screenshot()
	if err != nil {
		log.Println("screenshot:", err)
	}
	r, err := s.Reports.Add(reports.Report{Lat: round6(v.Lat), Lon: round6(v.Lon), GameTime: v.GameTime, Kmh: v.SpeedKmh,
		Loco: v.Loco, Note: note, Sim: s.Sim.ID()}, imgOrNil(img))
	if err != nil {
		return nil, err
	}
	log.Printf("report %d saved: %.6f, %.6f", r.ID, r.Lat, r.Lon)
	return &r, nil
}

func round6(x float64) float64 { return float64(int64(x*1e6+0.5*sign(x))) / 1e6 }
func sign(x float64) float64 {
	if x < 0 {
		return -1
	}
	return 1
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

// languages: built-in files plus files in Base\i18n (those win).
func (s *Server) langFile(code string) ([]byte, error) {
	code = strings.ToLower(filepath.Base(code))
	if b, err := os.ReadFile(filepath.Join(s.Base, "i18n", code+".json")); err == nil {
		return b, nil
	}
	return i18n.Files.ReadFile(code + ".json")
}

func (s *Server) languages() map[string]string {
	out := map[string]string{}
	add := func(name string, b []byte) {
		var m map[string]string
		if json.Unmarshal(b, &m) == nil {
			out[strings.TrimSuffix(name, ".json")] = m["_language"]
		}
	}
	ents, _ := fs.ReadDir(i18n.Files, ".")
	for _, e := range ents {
		b, _ := i18n.Files.ReadFile(e.Name())
		add(e.Name(), b)
	}
	files, _ := filepath.Glob(filepath.Join(s.Base, "i18n", "*.json"))
	for _, f := range files {
		b, _ := os.ReadFile(f)
		add(filepath.Base(f), b)
	}
	return out
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	web, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(web)))

	mux.HandleFunc("/api/update", func(w http.ResponseWriter, r *http.Request) {
		if s.ApplyUpdate == nil {
			writeJSON(w, map[string]any{"ok": false})
			return
		}
		err := s.ApplyUpdate()
		writeJSON(w, map[string]any{"ok": err == nil, "error": errStr(err)})
		if err == nil {
			go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
		}
	})
	mux.HandleFunc("/api/ui", func(w http.ResponseWriter, r *http.Request) {
		var c map[string]any
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		s.PushUI(c)
		writeJSON(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) { // a newer RailScope takes over
		writeJSON(w, map[string]any{"ok": true})
		log.Println("newer version started, quitting")
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
	})
	mux.HandleFunc("/api/bye", func(w http.ResponseWriter, r *http.Request) {
		s.seenMu.Lock()
		s.bye = time.Now()
		s.seenMu.Unlock()
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		s.touch()
		v := s.Poll()
		var pos map[string]any
		if v.OK && s.Route != nil {
			if l, km, d := s.Route.Nearest(route.LL{Lat: v.Lat, Lon: v.Lon}); l != nil && d < 60 {
				pos = map[string]any{"line": l.ID, "km": km}
			}
		}
		upd := s.UpdateAvailable != nil && s.UpdateAvailable()
		writeJSON(w, map[string]any{"view": v, "pos": pos, "update": upd, "reports": len(s.Reports.List()), "sim": s.Sim.ID(),
			"drive": s.Driver.Status(), "job": s.Jobs.Current(), "ui": s.popUI()})
	})
	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		changed := false
		s.cfgMu.Lock()
		if v := q.Get("frontOffset"); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				s.Cfg.FrontOffset = f
				s.Tracker.SetFrontOffset(f)
				changed = true
			}
		}
		if v, ok := q["language"]; ok {
			s.Cfg.Language = v[0]
			changed = true
		}
		c := s.Cfg
		s.cfgMu.Unlock()
		if changed {
			s.SaveConfig()
		}
		var views []string
		for k := range s.Jobs.Camera.Views {
			views = append(views, k)
		}
		sort.Strings(views)
		writeJSON(w, map[string]any{"config": c, "languages": s.languages(), "simulators": sim.Available(), "views": views})
	})
	mux.HandleFunc("/api/reports", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.Reports.List()) })
	mux.HandleFunc("/api/reports/new", func(w http.ResponseWriter, r *http.Request) {
		rep, err := s.Report(r.URL.Query().Get("note"))
		writeJSON(w, map[string]any{"ok": rep != nil && err == nil, "report": rep})
	})
	mux.HandleFunc("/api/reports/update", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		id, _ := strconv.Atoi(q.Get("id"))
		var note *string
		var done *bool
		if v, ok := q["note"]; ok {
			note = &v[0]
		}
		if v, ok := q["done"]; ok {
			b := v[0] == "1" || v[0] == "true"
			done = &b
		}
		err := s.Reports.Update(id, note, done)
		writeJSON(w, map[string]any{"ok": err == nil})
	})
	mux.Handle("/photos/", http.StripPrefix("/photos/", http.FileServer(http.Dir(s.Reports.Dir))))
	mux.HandleFunc("/api/routes", func(w http.ResponseWriter, r *http.Request) {
		var out []map[string]any
		dirs, _ := filepath.Glob(filepath.Join(s.Base, "routes", "*", "route.json"))
		sort.Strings(dirs)
		for _, f := range dirs {
			var m map[string]any
			b, _ := os.ReadFile(f)
			if json.Unmarshal(b, &m) == nil {
				m["id"] = filepath.Base(filepath.Dir(f))
				out = append(out, m)
			}
		}
		writeJSON(w, out)
	})
	mux.Handle("/routes/", http.StripPrefix("/routes/", http.FileServer(http.Dir(filepath.Join(s.Base, "routes")))))
	mux.HandleFunc("/i18n/", func(w http.ResponseWriter, r *http.Request) {
		b, err := s.langFile(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/i18n/"), ".json"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(b)
	})
	// ---- driving automation and jobs
	submit := func(w http.ResponseWriter, j jobs.Job) {
		id, err := s.Jobs.Submit(j)
		writeJSON(w, map[string]any{"ok": err == nil, "id": id, "error": errStr(err)})
	}
	num := func(r *http.Request, k string) float64 {
		f, _ := strconv.ParseFloat(r.URL.Query().Get(k), 64)
		return f
	}
	mux.HandleFunc("/api/route", func(w http.ResponseWriter, r *http.Request) {
		var out []map[string]any
		if s.Route != nil {
			for _, id := range s.Route.LineIDs() {
				l := s.Route.Lines[id]
				out = append(out, map[string]any{"id": id, "from": l.Km[0], "to": l.Km[len(l.Km)-1]})
			}
		}
		writeJSON(w, out)
	})
	mux.HandleFunc("/api/project", func(w http.ResponseWriter, r *http.Request) {
		if s.Route == nil {
			writeJSON(w, map[string]any{"ok": false})
			return
		}
		l, km, d := s.Route.Nearest(route.LL{Lat: num(r, "lat"), Lon: num(r, "lon")})
		if l == nil || d > 80 {
			writeJSON(w, map[string]any{"ok": false})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "line": l.ID, "km": km, "dist": d})
	})
	mux.HandleFunc("/api/drive", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		submit(w, jobs.Job{Title: "drive", Steps: []jobs.Step{{Op: "drive_to", Line: q.Get("line"), Km: num(r, "km"), Speed: num(r, "speed")}}})
	})
	mux.HandleFunc("/api/camera", func(w http.ResponseWriter, r *http.Request) {
		submit(w, jobs.Job{Title: "camera", Steps: []jobs.Step{{Op: "camera", View: r.URL.Query().Get("view")}}})
	})
	mux.HandleFunc("/api/shot", func(w http.ResponseWriter, r *http.Request) {
		st := []jobs.Step{}
		if v := r.URL.Query().Get("view"); v != "" {
			st = append(st, jobs.Step{Op: "camera", View: v})
		}
		submit(w, jobs.Job{Title: "screenshot", Steps: append(st, jobs.Step{Op: "screenshot"})})
	})
	mux.HandleFunc("/api/survey", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		views := strings.Split(q.Get("views"), ",")
		if q.Get("views") == "" {
			views = nil
		}
		submit(w, jobs.Job{Title: "survey", Steps: []jobs.Step{{Op: "survey", Line: q.Get("line"), From: num(r, "from"), To: num(r, "to"),
			Every: num(r, "every"), Speed: num(r, "speed"), Views: views}}})
	})
	mux.HandleFunc("/api/stop", func(w http.ResponseWriter, r *http.Request) { s.Jobs.Stop(); writeJSON(w, map[string]any{"ok": true}) })
	mux.HandleFunc("/api/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var j jobs.Job
			if err := json.NewDecoder(r.Body).Decode(&j); err != nil {
				writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			submit(w, j)
			return
		}
		writeJSON(w, map[string]any{"current": s.Jobs.Current(), "recent": s.Jobs.Recent(20)})
	})
	mux.Handle("/jobs/", http.StripPrefix("/jobs/", http.FileServer(http.Dir(filepath.Join(s.Jobs.Dir, "done")))))
	mux.HandleFunc("/api/controls", func(w http.ResponseWriter, r *http.Request) {
		c, err := s.Sim.Controls()
		writeJSON(w, map[string]any{"controls": c, "error": errStr(err)})
	})
	// ---- the user's own photos (JPEG with GPS) in data\photos
	photoDir := filepath.Join(s.Base, "data", "photos")
	os.MkdirAll(photoDir, 0o755)
	mux.HandleFunc("/api/photos", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, photos.List(photoDir)) })
	mux.Handle("/userphotos/", http.StripPrefix("/userphotos/", http.FileServer(http.Dir(photoDir))))
	return mux
}

func errStr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
