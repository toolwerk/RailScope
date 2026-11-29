// RailScope – companion for building and checking train simulator routes:
// live map with aerial imagery, the route's own data as layers, and reports with screenshots.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"railscope/internal/reports"
	"railscope/internal/server"
	"railscope/internal/sim"
	"railscope/internal/track"
	"railscope/internal/winapi"

	_ "railscope/internal/sim/demo"
	_ "railscope/internal/sim/tsc"
)

var version = "0.1.0"

func main() {
	exe, _ := os.Executable()
	base := flag.String("base", filepath.Dir(exe), "folder with config.json, routes, data")
	simID := flag.String("sim", "", "simulator adapter (overrides config): "+fmt.Sprint(sim.Available()))
	port := flag.Int("port", 0, "port (overrides config)")
	noBrowser := flag.Bool("nobrowser", false, "do not open the browser")
	flag.Parse()
	log.SetFlags(log.Ltime)
	winapi.Init()

	cfg := server.DefaultConfig()
	cfgPath := filepath.Join(*base, "config.json")
	if b, err := os.ReadFile(cfgPath); err == nil {
		if err := json.Unmarshal(b, &cfg); err != nil {
			log.Fatalf("config.json: %v", err)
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
		log.Fatal(err)
	}
	if err := s.Connect(); err != nil {
		log.Println("simulator:", err)
	}
	store, err := reports.Open(filepath.Join(*base, "data", "reports"))
	if err != nil {
		log.Fatal(err)
	}
	// reports of the earlier PowerShell map (RailWorks\Karte\Meldungen)
	if n, err := store.ImportLegacy(filepath.Join(filepath.Dir(*base), "Karte", "Meldungen")); err != nil {
		log.Println("import:", err)
	} else if n > 0 {
		log.Printf("%d reports imported from Karte\\Meldungen", n)
	}

	srv := &server.Server{Base: *base, Cfg: cfg, Sim: s, Tracker: track.New(cfg.FrontOffset), Reports: store}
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
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("port %d busy – is RailScope already running? (%v)", cfg.Port, err)
	}
	url := "http://" + addr + "/"
	log.Println("map:", url)
	log.Println("reports:", store.Dir)
	log.Println("close this window to quit")
	if !*noBrowser {
		winapi.OpenBrowser(url)
	}
	log.Fatal(http.Serve(ln, srv.Handler()))
}
