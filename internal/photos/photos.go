// Package photos lists the user's own photos (e.g. taken with a phone along the
// line) with position and viewing direction from their EXIF data.
// Supported: JPEG. iPhones store HEIC by default – set the camera to
// "Most Compatible" or export as JPEG.
package photos

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Photo struct {
	File      string   `json:"file"`
	Lat       float64  `json:"lat"`
	Lon       float64  `json:"lon"`
	Direction *float64 `json:"direction"` // degrees, true or magnetic north
	DirRef    string   `json:"dirRef,omitempty"`
	Time      string   `json:"time,omitempty"`
}

// List reads all JPEGs in dir that carry a GPS position.
func List(dir string) []Photo {
	var out []Photo
	files, _ := os.ReadDir(dir)
	for _, f := range files {
		n := strings.ToLower(f.Name())
		if f.IsDir() || !(strings.HasSuffix(n, ".jpg") || strings.HasSuffix(n, ".jpeg")) {
			continue
		}
		p, err := Read(filepath.Join(dir, f.Name()))
		if err == nil {
			p.File = f.Name()
			out = append(out, p)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Time < out[b].Time })
	return out
}

// Read extracts GPS position and direction from a JPEG.
func Read(path string) (Photo, error) {
	f, err := os.Open(path)
	if err != nil {
		return Photo{}, err
	}
	defer f.Close()
	head := make([]byte, 256*1024) // EXIF lives at the start of the file
	n, _ := f.Read(head)
	head = head[:n]
	i := bytes.Index(head, []byte("Exif\x00\x00"))
	if i < 0 {
		return Photo{}, errors.New("no EXIF")
	}
	return parseTIFF(head[i+6:])
}

func parseTIFF(t []byte) (Photo, error) {
	if len(t) < 8 {
		return Photo{}, errors.New("short EXIF")
	}
	var bo binary.ByteOrder = binary.LittleEndian
	if string(t[:2]) == "MM" {
		bo = binary.BigEndian
	}
	type entry struct {
		tag, typ uint16
		count    uint32
		val      []byte // raw value or offset bytes
	}
	ifd := func(off uint32) map[uint16]entry {
		m := map[uint16]entry{}
		if int(off)+2 > len(t) {
			return m
		}
		n := int(bo.Uint16(t[off:]))
		for k := 0; k < n; k++ {
			p := int(off) + 2 + 12*k
			if p+12 > len(t) {
				break
			}
			m[bo.Uint16(t[p:])] = entry{bo.Uint16(t[p:]), bo.Uint16(t[p+2:]), bo.Uint32(t[p+4:]), t[p+8 : p+12]}
		}
		return m
	}
	data := func(e entry, size int) []byte {
		if size <= 4 {
			return e.val[:size]
		}
		o := int(bo.Uint32(e.val))
		if o+size > len(t) {
			return nil
		}
		return t[o : o+size]
	}
	rational := func(e entry, i int) float64 {
		b := data(e, int(e.count)*8)
		if b == nil || len(b) < (i+1)*8 {
			return 0
		}
		num, den := bo.Uint32(b[i*8:]), bo.Uint32(b[i*8+4:])
		if den == 0 {
			return 0
		}
		return float64(num) / float64(den)
	}
	ascii := func(e entry) string {
		b := data(e, int(e.count))
		return strings.TrimRight(string(b), "\x00 ")
	}
	ifd0 := ifd(bo.Uint32(t[4:]))
	gp, ok := ifd0[0x8825]
	if !ok {
		return Photo{}, errors.New("no GPS data")
	}
	g := ifd(bo.Uint32(gp.val))
	lat, la := g[2]
	lon, lo := g[4]
	if !la || !lo {
		return Photo{}, errors.New("no GPS position")
	}
	dms := func(e entry) float64 { return rational(e, 0) + rational(e, 1)/60 + rational(e, 2)/3600 }
	p := Photo{Lat: dms(lat), Lon: dms(lon)}
	if r, ok := g[1]; ok && strings.HasPrefix(ascii(r), "S") {
		p.Lat = -p.Lat
	}
	if r, ok := g[3]; ok && strings.HasPrefix(ascii(r), "W") {
		p.Lon = -p.Lon
	}
	if d, ok := g[0x11]; ok {
		v := rational(d, 0)
		p.Direction = &v
		if r, ok := g[0x10]; ok {
			p.DirRef = ascii(r)
		}
	}
	if dt, ok := ifd0[0x0132]; ok {
		p.Time = ascii(dt)
	}
	return p, nil
}
