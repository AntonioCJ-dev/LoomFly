package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// The controller, read from the system. Browsers can do it too, but not always: one inside a Flatpak or a Snap may
// not see it. The page uses whichever of the two says something.

var padKeys = map[uint16]string{
	0x130: "a", 0x131: "b", 0x133: "x", 0x134: "y", 0x136: "lb", 0x137: "rb", 0x138: "lt", 0x139: "rt",
	0x13a: "back", 0x13b: "start", 0x220: "up", 0x221: "down", 0x222: "left", 0x223: "right",
}

type absRange struct{ min, max int32 }

type padState struct {
	on   map[string]bool
	axes map[string]float64
}

// read takes one event (struct input_event). ranges are those of the device, or nil for the usual ones.
func (p *padState) read(b []byte, ranges map[uint16]absRange) {
	if p.on == nil {
		p.on, p.axes = map[string]bool{}, map[string]float64{}
	}
	typ, code := binary.LittleEndian.Uint16(b[16:]), binary.LittleEndian.Uint16(b[18:])
	v := int32(binary.LittleEndian.Uint32(b[20:]))
	switch typ {
	case 1:
		if k := padKeys[code]; k != "" {
			p.on[k] = v != 0
		}
	case 3:
		switch code {
		case 0x10:
			p.on["left"], p.on["right"] = v < 0, v > 0
		case 0x11:
			p.on["up"], p.on["down"] = v < 0, v > 0
		case 0, 1, 3, 4:
			r, ok := ranges[code]
			if !ok || r.max <= r.min {
				r = absRange{-32768, 32767}
			}
			f := (float64(v)-float64(r.min))/(float64(r.max)-float64(r.min))*2 - 1
			if math.Abs(f) < 0.25 {
				f = 0
			}
			p.axes[map[uint16]string{0: "lx", 1: "ly", 3: "rx", 4: "ry"}[code]] = f
		case 2, 5:
			r, ok := ranges[code]
			if !ok || r.max <= r.min {
				r = absRange{0, 255}
			}
			p.on[map[uint16]string{2: "lt", 5: "rt"}[code]] = float64(v-r.min) > float64(r.max-r.min)*0.4
		}
	}
}

func (p *padState) String() string {
	out := []string{}
	for k, on := range p.on {
		if on {
			out = append(out, k)
		}
	}
	for k, v := range p.axes {
		if v != 0 {
			out = append(out, fmt.Sprintf("%s=%.2f", k, v))
		}
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

func ioctl(fd uintptr, req uintptr, p unsafe.Pointer) bool {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(p))
	return e == 0
}

func ior(nr, size uintptr) uintptr { return 2<<30 | size<<16 | 'E'<<8 | nr }

type padDevice struct {
	name   string
	steam  bool // the one that Steam makes from the real ones
	ranges map[uint16]absRange
	f      *os.File
}

func openPad(path string) *padDevice {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	fd := f.Fd()
	var keys [96]byte
	if !ioctl(fd, ior(0x20+1, uintptr(len(keys))), unsafe.Pointer(&keys[0])) || keys[0x130/8]&(1<<(0x130%8)) == 0 {
		f.Close()
		return nil
	}
	d := &padDevice{f: f, ranges: map[uint16]absRange{}}
	var name [128]byte
	if ioctl(fd, ior(0x06, uintptr(len(name))), unsafe.Pointer(&name[0])) {
		d.name = strings.TrimRight(string(name[:]), "\x00")
	}
	var id [4]uint16
	if ioctl(fd, ior(0x02, 8), unsafe.Pointer(&id[0])) {
		d.steam = id[1] == 0x28de && id[2] == 0x11ff
		d.name += fmt.Sprintf(" [%04x:%04x]", id[1], id[2])
	}
	for _, a := range []uint16{0, 1, 2, 3, 4, 5} {
		var info [6]int32
		if ioctl(fd, ior(0x40+uintptr(a), 24), unsafe.Pointer(&info[0])) {
			d.ranges[a] = absRange{info[1], info[2]}
		}
	}
	return d
}

type padReader struct {
	mu    sync.Mutex
	open  map[string]*padDevice
	state map[string]*padState
	last  string
	subs  map[chan string]bool
	once  sync.Once
}

var pads = &padReader{open: map[string]*padDevice{}, state: map[string]*padState{}, subs: map[chan string]bool{}}

// listen starts reading (once) and gives the state every time it changes.
func (r *padReader) listen() (ch chan string, stop func()) {
	ch = make(chan string, 32)
	r.mu.Lock()
	r.subs[ch] = true
	r.mu.Unlock()
	r.once.Do(func() { go r.look() })
	return ch, func() { r.mu.Lock(); delete(r.subs, ch); r.mu.Unlock() }
}

func (r *padReader) names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []string{}
	for p, d := range r.open {
		out = append(out, filepath.Base(p)+" "+d.name)
	}
	sort.Strings(out)
	return out
}

func (r *padReader) look() {
	failed := map[string]time.Time{}
	for ; ; time.Sleep(2 * time.Second) {
		files, _ := filepath.Glob("/dev/input/event*")
		for _, p := range files {
			r.mu.Lock()
			known := r.open[p] != nil
			r.mu.Unlock()
			st, err := os.Stat(p)
			if known || err != nil || failed[p].Equal(st.ModTime()) {
				continue
			}
			if d := openPad(p); d != nil {
				windowLog("controller: %s %s", p, d.name)
				r.mu.Lock()
				r.open[p], r.state[p] = d, &padState{}
				r.mu.Unlock()
				go r.follow(p, d)
			} else {
				failed[p] = st.ModTime()
			}
		}
	}
}

func (r *padReader) follow(p string, d *padDevice) {
	b := make([]byte, 24*32)
	for {
		n, err := d.f.Read(b)
		if err != nil {
			break
		}
		r.mu.Lock()
		for i := 0; i+24 <= n; i += 24 {
			r.state[p].read(b[i:], d.ranges)
		}
		r.tell()
		r.mu.Unlock()
	}
	d.f.Close()
	r.mu.Lock()
	delete(r.open, p)
	delete(r.state, p)
	r.tell()
	r.mu.Unlock()
}

// tell joins all the controllers. With Steam's in place, the real ones would say everything twice.
func (r *padReader) tell() {
	steam := false
	for _, d := range r.open {
		steam = steam || d.steam
	}
	all := padState{on: map[string]bool{}, axes: map[string]float64{}}
	for p, s := range r.state {
		if d := r.open[p]; d == nil || steam && !d.steam {
			continue
		}
		for k, v := range s.on {
			all.on[k] = all.on[k] || v
		}
		for k, v := range s.axes {
			if math.Abs(v) > math.Abs(all.axes[k]) {
				all.axes[k] = v
			}
		}
	}
	now := all.String()
	if now == r.last {
		return
	}
	r.last = now
	for ch := range r.subs {
		select {
		case ch <- now:
		default: // a page that doesn't listen any more
		}
	}
}
