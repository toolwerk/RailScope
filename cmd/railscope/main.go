// RailScope – companion for building and checking train simulator routes:
// live map with aerial imagery, the route's own data as layers, and reports with screenshots.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"railscope/internal/drive"
	"railscope/internal/jobs"
	"railscope/internal/reports"
	"railscope/internal/route"
	"railscope/internal/server"
	"railscope/internal/sim"
	"railscope/internal/track"
	"railscope/internal/winapi"

	_ "railscope/internal/sim/demo"
	_ "railscope/internal/sim/tsc"
	_ "railscope/internal/sim/tsw"
)

var version = "0.2.0"

func main() {
	exe, _ := os.Executable()
	base := flag.String("base", filepath.Dir(exe), "folder with config.json, routes, data")
	simID := flag.String("sim", "", "simulator adapter (overrides config): "+fmt.Sprint(sim.Available()))
	port := flag.Int("port", 0, "port (overrides config)")
	noBrowser := flag.Bool("nobrowser", false, "do not open the browser")
	restarted := flag.Bool("restarted", false, "internal: started by an update, the window is already open")
	replace := flag.Bool("replace", false, "internal: started by an update at program start, an older instance may still run")
	flag.Parse()
	log.SetFlags(log.Ldate | log.Ltime)
	winapi.Init()
	if updateAvailable() && !*noBrowser { // started by the user while an update is waiting
		if applyUpdate(append(os.Args[1:], "-replace")...) == nil {
			return
		}
	}
	go cleanupOld()
	// no console window: log into data\railscope.log, show fatal errors in a dialog
	os.MkdirAll(filepath.Join(*base, "data"), 0o755)
	if lf, err := os.OpenFile(filepath.Join(*base, "data", "railscope.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		log.SetOutput(lf) // no console (windowsgui): stderr is not usable
	}
	fatal := func(format string, a ...any) {
		msg := fmt.Sprintf(format, a...)
		log.Println(msg)
		winapi.MessageBox("RailScope", msg, true)
		os.Exit(1)
	}

	cfg := server.DefaultConfig()
	cfgPath := filepath.Join(*base, "config.json")
	if b, err := os.ReadFile(cfgPath); err == nil {
		if err := json.Unmarshal(b, &cfg); err != nil {
			fatal("config.json: %v", err)
		}
	}
	if *simID != "" {
		cfg.Sim = *simID
	}
	if *port != 0 {
		cfg.Port = *port
	}
	if cfg.SimOptions == nil {
		cfg.SimOptions = map[string]string{}
	}
	opts := map[string]string{"route": filepath.Join(*base, "routes", cfg.Route)} // defaults for adapters
	for k, v := range cfg.SimOptions {
		opts[k] = v
	}

	fmt.Printf("RailScope %s – %s\n", version, cfg.Sim)
	s, err := sim.New(cfg.Sim, opts)
	if err != nil {
		fatal("%v", err)
	}
	if err := s.Connect(); err != nil {
		log.Println("simulator:", err)
	}
	store, err := reports.Open(filepath.Join(*base, "data", "reports"))
	if err != nil {
		fatal("%v", err)
	}
	// reports of the earlier PowerShell map (RailWorks\Karte\Meldungen)
	if n, err := store.ImportLegacy(filepath.Join(filepath.Dir(*base), "Karte", "Meldungen")); err != nil {
		log.Println("import:", err)
	} else if n > 0 {
		log.Printf("%d reports imported from Karte\\Meldungen", n)
	}

	srv := &server.Server{Base: *base, Cfg: cfg, Sim: s, Tracker: track.New(cfg.FrontOffset), Reports: store}
	if rt, err := route.Load(filepath.Join(*base, "routes", cfg.Route)); err != nil {
		log.Println("route:", err)
	} else {
		srv.Route = rt
	}
	srv.Driver = &drive.Driver{Sim: s, Route: srv.Route, Fixed: cfg.Levers,
		FrontOffset: func() float64 { return srv.Tracker.FrontOffset() }}
	cam := jobs.DefaultCamera(cfg.Sim)
	if cfg.Camera != nil {
		cam = *cfg.Camera
	}
	srv.Jobs = &jobs.Runner{Dir: filepath.Join(*base, "data", "jobs"), Sim: s, Route: srv.Route, Driver: srv.Driver, Camera: cam,
		Report: func(note string) error { _, err := srv.Report(note); return err }, UI: srv.PushUI}
	go srv.Jobs.Loop(context.Background())
	if _, err := os.Stat(cfgPath); err != nil {
		srv.SaveConfig()
	}

	// hotkeys: a report while the simulator has the focus
	go func() {
		was := false
		for range time.Tick(100 * time.Millisecond) {
			down := false
			for _, k := range cfg.Hotkeys {
				down = down || winapi.KeyDown(k)
			}
			if down && !was {
				if r, err := srv.Report(""); err != nil {
					log.Println("report:", err)
				} else if r == nil {
					log.Println("report: no position (is a session running?)")
				}
			}
			was = down
		}
	}()

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	url := "http://" + addr + "/"
	profile := filepath.Join(*base, "data", "window")
	var ln net.Listener
	for i := 0; i < 20; i++ { // after an update the old instance may still hold the port for a moment
		if ln, err = net.Listen("tcp", addr); err == nil || !(*restarted || *replace) {
			break
		}
		if *replace && i == 0 { // an older RailScope is still running: ask it to make room for the new version
			if r, e := http.Get(url + "api/quit"); e == nil {
				r.Body.Close()
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil { // already running: just open another window onto it
		if _, err2 := http.Get(url + "api/config"); err2 == nil {
			winapi.AppWindow(url, profile+"2", 1600, 1000)
			return
		}
		fatal("Port %d ist belegt / port %d is busy: %v", cfg.Port, cfg.Port, err)
	}
	log.Println("map:", url, "reports:", store.Dir)
	go func() { log.Println(http.Serve(ln, srv.Handler())) }()
	if *noBrowser {
		select {}
	}
	// Edge may hand the window over to another process at once, so the window's
	// own requests tell us whether it is still open.
	srv.UpdateAvailable = updateAvailable
	srv.ApplyUpdate = func() error { return applyUpdate("-restarted") }
	if !*restarted {
		go winapi.AppWindow(url, profile, 1600, 1000)
	}
	for !srv.Idle() {
		time.Sleep(time.Second)
	}
	log.Println("window closed, quitting")
}
