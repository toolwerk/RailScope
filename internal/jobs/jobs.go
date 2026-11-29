// Package jobs runs scripted tasks: drive to a chainage, switch the camera,
// take screenshots, survey a whole line. Jobs are JSON files in data\jobs\inbox;
// the user interface creates them the same way an outside program (or Claude) does.
// Results – a result.json and the pictures – go to data\jobs\done\<id>\.
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"railscope/internal/drive"
	"railscope/internal/route"
	"railscope/internal/sim"
	"railscope/internal/winapi"
)

// Step is one instruction. Op decides which fields are used.
type Step struct {
	Op      string   `json:"op"`                // drive_to, stop, wait, camera, screenshot, report, survey, set
	Line    string   `json:"line,omitempty"`    // drive_to, survey
	Km      float64  `json:"km,omitempty"`      // drive_to
	Speed   float64  `json:"speed,omitempty"`   // km/h, drive_to, survey
	Seconds float64  `json:"seconds,omitempty"` // wait
	View    string   `json:"view,omitempty"`    // camera: cab, external, trackside, free, headout, ...
	Name    string   `json:"name,omitempty"`    // screenshot file name (without .jpg)
	Screen  bool     `json:"screen,omitempty"`  // screenshot: whole screen instead of the simulator window
	Note    string   `json:"note,omitempty"`    // report
	From    float64  `json:"from,omitempty"`    // survey: km
	To      float64  `json:"to,omitempty"`      // survey: km
	Every   float64  `json:"every,omitempty"`   // survey: metres between stops (default 200)
	Views   []string `json:"views,omitempty"`   // survey: camera views per stop (default cab)
	Control string   `json:"control,omitempty"` // set
	Window  string   `json:"window,omitempty"`  // screenshot: title prefix of another window, e.g. "RailScope"
	Size    []int    `json:"size,omitempty"`    // screenshot: resize that window to [width, height] first
	UI      map[string]any `json:"ui,omitempty"` // map: view, base, compare, ratio, layers, open, follow, stop
	Value   float64  `json:"value,omitempty"`   // set
}

type Job struct {
	ID    string `json:"id"`
	Title string `json:"title,omitempty"`
	Steps []Step `json:"steps"`
}

type Shot struct {
	Name string  `json:"name"`
	File string  `json:"file"`
	View string  `json:"view,omitempty"`
	Line string  `json:"line,omitempty"`
	Km   float64 `json:"km"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
	Time string  `json:"time"`
}

type Result struct {
	ID       string   `json:"id"`
	Title    string   `json:"title,omitempty"`
	Status   string   `json:"status"` // queued, running, done, failed, stopped
	Step     int      `json:"step"`   // current step (1-based)
	Steps    int      `json:"steps"`
	Started  string   `json:"started,omitempty"`
	Finished string   `json:"finished,omitempty"`
	Error    string   `json:"error,omitempty"`
	Log      []string `json:"log"`
	Shots    []Shot   `json:"shots"`
}

// Camera describes how to reach the simulator window and its camera keys.
type Camera struct {
	Window []string          `json:"window"` // title prefixes of the simulator window
	Views  map[string]string `json:"views"`  // view name -> key, e.g. "1", "shift+2", "F4"
}

// DefaultCamera returns the camera setup of an adapter id.
func DefaultCamera(simID string) Camera {
	switch simID {
	case "tsc":
		return Camera{Window: []string{"Train Simulator"}, Views: map[string]string{
			"cab": "1", "external": "2", "rear": "3", "trackside": "4", "passenger": "5", "coupling": "6",
			"yard": "7", "free": "8", "headout": "shift+2"}}
	}
	return Camera{Views: map[string]string{}}
}

// Report is how a job creates a user report (implemented by the server).
type Reporter func(note string) error

type Runner struct {
	Dir    string // data\jobs
	Sim    sim.Simulator
	Route  *route.Route
	Driver *drive.Driver
	Camera Camera
	Report Reporter
	UI     func(map[string]any) // hands a view command to the user interface (op "map")

	mu      sync.Mutex
	current *Result
	cancel  context.CancelFunc
}

func (r *Runner) inbox() string         { return filepath.Join(r.Dir, "inbox") }
func (r *Runner) done(id string) string { return filepath.Join(r.Dir, "done", id) }

// Submit queues a job (writes it into the inbox).
func (r *Runner) Submit(j Job) (string, error) {
	if j.ID == "" {
		j.ID = time.Now().Format("20060102-150405.000")
	}
	j.ID = strings.NewReplacer("/", "_", "\\", "_", "..", "_", ":", "_").Replace(j.ID)
	if len(j.Steps) == 0 {
		return "", errors.New("job without steps")
	}
	os.MkdirAll(r.inbox(), 0o755)
	b, _ := json.MarshalIndent(j, "", "  ")
	return j.ID, os.WriteFile(filepath.Join(r.inbox(), j.ID+".json"), b, 0o644)
}

// Stop aborts the running job and the driving.
func (r *Runner) Stop() {
	r.mu.Lock()
	c := r.cancel
	r.mu.Unlock()
	if c != nil {
		c()
	}
	r.Driver.Stop()
}

// Current returns the running job, if any.
func (r *Runner) Current() *Result {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == nil {
		return nil
	}
	c := *r.current
	c.Log = append([]string{}, c.Log...)   // never nil: the UI expects arrays, not null
	c.Shots = append([]Shot{}, c.Shots...)
	return &c
}

// Recent lists the latest finished jobs (newest first).
func (r *Runner) Recent(n int) []Result {
	dirs, _ := filepath.Glob(filepath.Join(r.Dir, "done", "*", "result.json"))
	sort.Sort(sort.Reverse(sort.StringSlice(dirs)))
	var out []Result
	for _, f := range dirs {
		if len(out) >= n {
			break
		}
		var res Result
		if b, err := os.ReadFile(f); err == nil && json.Unmarshal(b, &res) == nil {
			out = append(out, res)
		}
	}
	return out
}

// Loop processes the inbox until ctx ends.
func (r *Runner) Loop(ctx context.Context) {
	os.MkdirAll(r.inbox(), 0o755)
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
		files, _ := filepath.Glob(filepath.Join(r.inbox(), "*.json"))
		sort.Strings(files)
		for _, f := range files {
			r.runFile(ctx, f)
		}
	}
}

func (r *Runner) runFile(ctx context.Context, f string) {
	b, err := os.ReadFile(f)
	if err != nil {
		return
	}
	var j Job
	if err := json.Unmarshal(b, &j); err != nil {
		j = Job{ID: strings.TrimSuffix(filepath.Base(f), ".json")}
	}
	if j.ID == "" {
		j.ID = strings.TrimSuffix(filepath.Base(f), ".json")
	}
	dir := r.done(j.ID)
	os.MkdirAll(dir, 0o755)
	os.Rename(f, filepath.Join(dir, "job.json"))
	res := &Result{ID: j.ID, Title: j.Title, Status: "running", Steps: len(j.Steps), Started: now(), Log: []string{}, Shots: []Shot{}}
	jctx, cancel := context.WithCancel(ctx)
	r.mu.Lock()
	r.current, r.cancel = res, cancel
	r.mu.Unlock()
	if err != nil {
		r.fail(res, fmt.Errorf("job file is not valid JSON: %v", err))
	} else {
		for i, s := range j.Steps {
			r.mu.Lock()
			res.Step = i + 1
			r.mu.Unlock()
			if err := r.step(jctx, res, dir, s); err != nil {
				r.fail(res, err)
				break
			}
		}
	}
	cancel()
	r.mu.Lock()
	if res.Status == "running" {
		res.Status = "done"
	}
	res.Finished = now()
	r.current, r.cancel = nil, nil
	r.mu.Unlock()
	b, _ = json.MarshalIndent(res, "", "  ")
	os.WriteFile(filepath.Join(dir, "result.json"), b, 0o644)
}

func now() string { return time.Now().Format("2006-01-02 15:04:05") }

func (r *Runner) logf(res *Result, format string, a ...any) {
	r.mu.Lock()
	res.Log = append(res.Log, time.Now().Format("15:04:05 ")+fmt.Sprintf(format, a...))
	r.mu.Unlock()
}

func (r *Runner) fail(res *Result, err error) {
	r.mu.Lock()
	if err.Error() == "stopped" {
		res.Status = "stopped"
	} else {
		res.Status, res.Error = "failed", err.Error()
	}
	r.mu.Unlock()
	r.logf(res, "%v", err)
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return errors.New("stopped")
	case <-time.After(d):
		return nil
	}
}

func (r *Runner) step(ctx context.Context, res *Result, dir string, s Step) error {
	switch s.Op {
	case "drive_to":
		r.logf(res, "drive to km %.3f (line %s, %.0f km/h)", s.Km, s.Line, s.Speed)
		return r.Driver.DriveTo(ctx, s.Line, s.Km, s.Speed)
	case "stop":
		r.Driver.Stop()
		return nil
	case "wait":
		return sleep(ctx, time.Duration(s.Seconds*float64(time.Second)))
	case "camera":
		return r.camera(ctx, s.View)
	case "screenshot":
		if s.Window != "" {
			return r.windowShot(res, dir, s)
		}
		return r.shot(res, dir, s.Name, "", s.Screen)
	case "map":
		if r.UI == nil {
			return errors.New("no user interface")
		}
		r.UI(s.UI)
		wait := s.Seconds
		if wait <= 0 {
			wait = 4 // tiles need a moment
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(wait * float64(time.Second))):
		}
		return nil
	case "report":
		if r.Report == nil {
			return errors.New("reports not available")
		}
		return r.Report(s.Note)
	case "set":
		return r.Sim.SetControl(s.Control, s.Value)
	case "survey":
		return r.survey(ctx, res, dir, s)
	}
	return fmt.Errorf("unknown op %q", s.Op)
}

func (r *Runner) camera(ctx context.Context, view string) error {
	key, ok := r.Camera.Views[view]
	if !ok {
		return fmt.Errorf("unknown camera view %q", view)
	}
	h := winapi.FindWindow(r.Camera.Window)
	if h == 0 {
		return errors.New("simulator window not found")
	}
	winapi.Activate(h)
	vk, shift, err := keyCode(key)
	if err != nil {
		return err
	}
	winapi.PressKey(vk, shift)
	return sleep(ctx, 1500*time.Millisecond) // let the camera settle and the scenery load
}

// keyCode: "1".."9", "a".."z", "F1".."F12", optional "shift+" prefix.
func keyCode(k string) (int, bool, error) {
	k = strings.ToLower(strings.TrimSpace(k))
	shift := strings.HasPrefix(k, "shift+")
	k = strings.TrimPrefix(k, "shift+")
	switch {
	case len(k) == 1 && (k[0] >= '0' && k[0] <= '9' || k[0] >= 'a' && k[0] <= 'z'):
		return int(strings.ToUpper(k)[0]), shift, nil
	case len(k) >= 2 && k[0] == 'f':
		var n int
		if _, err := fmt.Sscanf(k[1:], "%d", &n); err == nil && n >= 1 && n <= 12 {
			return 0x6F + n, shift, nil
		}
	}
	return 0, false, fmt.Errorf("unknown key %q", k)
}

func (r *Runner) shot(res *Result, dir, name, view string, screen bool) error {
	var img *image.RGBA
	var err error
	if screen {
		img, err = winapi.Screenshot()
	} else {
		img, err = winapi.CaptureWindow(winapi.FindWindow(r.Camera.Window))
	}
	if err != nil {
		return fmt.Errorf("screenshot: %v", err)
	}
	if name == "" {
		name = fmt.Sprintf("shot_%03d", len(res.Shots)+1)
	}
	file := name + ".jpg"
	f, err := os.Create(filepath.Join(dir, file))
	if err != nil {
		return err
	}
	jpeg.Encode(f, img, &jpeg.Options{Quality: 88})
	f.Close()
	sh := Shot{Name: name, File: file, View: view, Time: now()}
	if st, err := r.Sim.State(); err == nil && st.OK {
		sh.Lat, sh.Lon = st.Lat, st.Lon
		if r.Route != nil {
			if l, km, d := r.Route.Nearest(route.LL{Lat: st.Lat, Lon: st.Lon}); l != nil && d < 60 {
				sh.Line, sh.Km = l.ID, math.Round(km*10000)/10000
			}
		}
	}
	r.mu.Lock()
	res.Shots = append(res.Shots, sh)
	r.mu.Unlock()
	r.logf(res, "screenshot %s", file)
	return nil
}

func (r *Runner) survey(ctx context.Context, res *Result, dir string, s Step) error {
	every := s.Every
	if every <= 0 {
		every = 200
	}
	views := s.Views
	if len(views) == 0 {
		views = []string{"cab"}
	}
	stepKm := every / 1000
	if s.To < s.From {
		stepKm = -stepKm
	}
	n := int(math.Floor(math.Abs(s.To-s.From)/math.Abs(stepKm))) + 1
	r.logf(res, "survey line %s km %.3f–%.3f, %d stops", s.Line, s.From, s.To, n)
	for i := 0; i < n; i++ {
		km := s.From + float64(i)*stepKm
		if err := r.Driver.DriveTo(ctx, s.Line, km, s.Speed); err != nil {
			return err
		}
		for _, v := range views {
			if err := r.camera(ctx, v); err != nil {
				return err
			}
			if err := r.shot(res, dir, fmt.Sprintf("km%07.3f_%s", km, v), v, false); err != nil {
				return err
			}
		}
		if len(views) > 0 && views[0] != "cab" { // back into the cab for driving
			r.camera(ctx, "cab")
		}
	}
	return nil
}

// windowShot captures another window (e.g. RailScope itself for documentation pictures).
func (r *Runner) windowShot(res *Result, dir string, s Step) error {
	h := winapi.FindWindow([]string{s.Window})
	if h == 0 {
		return fmt.Errorf("window %q not found", s.Window)
	}
	if len(s.Size) == 2 {
		winapi.Resize(h, s.Size[0], s.Size[1])
	}
	winapi.Activate(h)
	time.Sleep(500 * time.Millisecond)
	img, err := winapi.CaptureWindowContent(h)
	if err != nil {
		img, err = winapi.CaptureWindow(h)
	}
	if err != nil {
		return fmt.Errorf("screenshot: %v", err)
	}
	name := s.Name
	if name == "" {
		name = fmt.Sprintf("window_%03d", len(res.Shots)+1)
	}
	file := name + ".png"
	f, err := os.Create(filepath.Join(dir, file))
	if err != nil {
		return err
	}
	png.Encode(f, img)
	f.Close()
	r.mu.Lock()
	res.Shots = append(res.Shots, Shot{Name: name, File: file, View: "window", Time: now()})
	r.mu.Unlock()
	r.logf(res, "window screenshot %s", file)
	return nil
}
