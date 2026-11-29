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
	"railscope/internal/reports"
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
	lastMu  sync.Mutex
	last    track.View
	seenMu  sync.Mutex
	seen    time.Time // last request from the window
	bye     time.Time // window said goodbye (closed or reloading)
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

	mux.HandleFunc("/api/bye", func(w http.ResponseWriter, r *http.Request) {
		s.seenMu.Lock()
		s.bye = time.Now()
		s.seenMu.Unlock()
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		s.touch()
		writeJSON(w, map[string]any{"view": s.Poll(), "reports": len(s.Reports.List()), "sim": s.Sim.ID()})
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
		writeJSON(w, map[string]any{"config": c, "languages": s.languages(), "simulators": sim.Available()})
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
	return mux
}
