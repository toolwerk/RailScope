// Package reports stores the user's route reports ("Meldungen"): position,
// game time, loco, a note and a screenshot. Kept as one JSON file plus JPEGs
// so that both the user and Claude can read them directly.
package reports

import (
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Report struct {
	ID       int      `json:"id"`
	Lat      float64  `json:"lat"`
	Lon      float64  `json:"lon"`
	GameTime string   `json:"spielzeit"`
	Kmh      *float64 `json:"kmh"`
	Loco     string   `json:"loco"`
	Created  string   `json:"erfasst"`
	Note     string   `json:"notiz"`
	Photo    string   `json:"foto"`
	Done     bool     `json:"erledigt"`
	Sim      string   `json:"sim,omitempty"`
}

type Store struct {
	mu   sync.Mutex
	Dir  string
	list []*Report
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{Dir: dir}
	b, err := os.ReadFile(s.file())
	if err == nil {
		b = trimBOM(b)
		if err := json.Unmarshal(b, &s.list); err != nil {
			return nil, fmt.Errorf("%s: %v", s.file(), err)
		}
	}
	return s, nil
}

func trimBOM(b []byte) []byte {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return b[3:]
	}
	return b
}

func (s *Store) file() string { return filepath.Join(s.Dir, "meldungen.json") }

func (s *Store) save() error {
	b, err := json.MarshalIndent(s.list, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.file() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.file())
}

// ImportLegacy copies reports and photos of the earlier PowerShell map (Karte\Meldungen) once.
func (s *Store) ImportLegacy(dir string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.list) > 0 {
		return 0, nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "meldungen.json"))
	if err != nil {
		return 0, nil
	}
	var old []*Report
	if err := json.Unmarshal(trimBOM(b), &old); err != nil {
		return 0, err
	}
	for _, r := range old {
		if r.Photo != "" {
			copyFile(filepath.Join(dir, r.Photo), filepath.Join(s.Dir, r.Photo))
		}
	}
	s.list = old
	return len(old), s.save()
}

func copyFile(a, b string) {
	in, err := os.Open(a)
	if err != nil {
		return
	}
	defer in.Close()
	out, err := os.Create(b)
	if err != nil {
		return
	}
	defer out.Close()
	io.Copy(out, in)
}

func (s *Store) List() []Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Report, len(s.list))
	for i, r := range s.list {
		out[i] = *r
	}
	return out
}

// Add stores a new report; img may be nil (no screenshot available).
func (s *Store) Add(r Report, img image.Image) (Report, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range s.list {
		if x.ID >= r.ID {
			r.ID = x.ID + 1
		}
	}
	if r.ID == 0 {
		r.ID = 1
	}
	r.Created = time.Now().Format("2006-01-02 15:04:05")
	if img != nil {
		r.Photo = fmt.Sprintf("meldung_%03d.jpg", r.ID)
		f, err := os.Create(filepath.Join(s.Dir, r.Photo))
		if err == nil {
			jpeg.Encode(f, img, &jpeg.Options{Quality: 85})
			f.Close()
		} else {
			r.Photo = ""
		}
	}
	c := r
	s.list = append(s.list, &c)
	return r, s.save()
}

// Update changes note and/or done flag (nil = unchanged).
func (s *Store) Update(id int, note *string, done *bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.list {
		if r.ID == id {
			if note != nil {
				r.Note = *note
			}
			if done != nil {
				r.Done = *done
			}
			return s.save()
		}
	}
	return fmt.Errorf("report %d not found", id)
}
