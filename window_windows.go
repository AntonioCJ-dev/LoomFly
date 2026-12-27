//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

var (
	user32                    = syscall.NewLazyDLL("user32.dll")
	dwmapi                    = syscall.NewLazyDLL("dwmapi.dll")
	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	procMessageBoxW           = user32.NewProc("MessageBoxW")
	procShowWindow            = user32.NewProc("ShowWindow")
	procSetForeground         = user32.NewProc("SetForegroundWindow")
	procIsIconic              = user32.NewProc("IsIconic")
	procIsZoomed              = user32.NewProc("IsZoomed")
	procGetDpiForSystem       = user32.NewProc("GetDpiForSystem")
	procGetDpiForWindow       = user32.NewProc("GetDpiForWindow")
	procSystemParamsInfo      = user32.NewProc("SystemParametersInfoW")
	procGetWindowRect         = user32.NewProc("GetWindowRect")
	procSetWindowPos          = user32.NewProc("SetWindowPos")
	procMonitorFromRect       = user32.NewProc("MonitorFromRect")
	procGetMonitorInfoW       = user32.NewProc("GetMonitorInfoW")
)

type rect struct{ Left, Top, Right, Bottom int32 }

type monitorInfo struct {
	CbSize  uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

// windowState is persisted between sessions (physical pixels).
type windowState struct {
	X, Y, W, H int32
	Maximized  bool
}

func messageBox(title, text string, flags uintptr) int {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	r, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), flags)
	return int(r)
}

func fatal(msg string) { messageBox("Loomfly", msg, 0x10); os.Exit(1) }

func systemDPI() int32 {
	if procGetDpiForSystem.Find() == nil {
		if d, _, _ := procGetDpiForSystem.Call(); d > 0 {
			return int32(d)
		}
	}
	return 96
}

func primaryWorkArea() rect {
	var r rect
	const spiGetWorkArea = 0x0030
	procSystemParamsInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&r)), 0)
	if r.Right-r.Left <= 0 {
		r = rect{0, 0, 1280, 720}
	}
	return r
}

// workAreaFor returns the work area of the monitor that contains r (falls back to primary).
func workAreaFor(r rect) (rect, bool) {
	const monitorDefaultToNull = 0
	h, _, _ := procMonitorFromRect.Call(uintptr(unsafe.Pointer(&r)), monitorDefaultToNull)
	if h == 0 {
		return primaryWorkArea(), false
	}
	mi := monitorInfo{CbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
	procGetMonitorInfoW.Call(h, uintptr(unsafe.Pointer(&mi)))
	return mi.Work, true
}

func clamp(v, lo, hi int32) int32 {
	if hi < lo {
		hi = lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func runWindow(url string, s *Server) {
	dpi := systemDPI()
	scale := func(v int32) int32 { return v * dpi / 96 }
	wa := primaryWorkArea()
	waW, waH := wa.Right-wa.Left, wa.Bottom-wa.Top

	// Default: 1320x860 logical pixels, but never more than 92 % of the screen's usable area.
	w := clamp(scale(1320), scale(640), waW*92/100)
	h := clamp(scale(860), scale(400), waH*92/100)
	minW, minH := clamp(scale(640), 320, waW), clamp(scale(400), 240, waH)

	statePath := filepath.Join(s.m.dataDir, "window.json")
	var saved windowState
	haveSaved := readJSON(statePath, &saved) && saved.W > 0 && saved.H > 0

	// Decide the final placement before the window exists, so it opens there directly.
	opts := webview2.WindowOptions{
		Title:      appTitle,
		Width:      uint(w),
		Height:     uint(h),
		IconId:     1,
		Center:     true,
		Background: splashColor(s.m.settings.Theme, s.m.settings.Style),
	}
	if haveSaved {
		r := rect{saved.X, saved.Y, saved.X + saved.W, saved.Y + saved.H}
		if mwa, ok := workAreaFor(r); ok {
			mw, mh := mwa.Right-mwa.Left, mwa.Bottom-mwa.Top
			sw, sh := clamp(saved.W, minW, mw), clamp(saved.H, minH, mh)
			opts.HasPlacement = true
			opts.X, opts.Y = clamp(saved.X, mwa.Left, mwa.Right-sw), clamp(saved.Y, mwa.Top, mwa.Bottom-sh)
			opts.W, opts.H = sw, sh
		}
		opts.Maximized = saved.Maximized
	}

	// Watched from before the window exists: creating it may be what hangs. wv is only used on the UI thread
	// and by Dispatch, once it is there.
	var win atomic.Pointer[webview2.WebView]
	watch := &rescuer{r: rescue{level: s.rescued}, s: s, win: &win, url: url}
	stopWatch := make(chan struct{})
	defer close(stopWatch)
	go watch.run(stopWatch)

	wv := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:         os.Getenv("LOOMFLY_DEBUG") != "",
		AutoFocus:     true,
		DataPath:      webviewFolder(s.m.dataDir, s.rescued, 6*time.Second),
		WindowOptions: opts,
		ProcessFailed: func(kind int) { go watch.failed(kind) },
	})
	if wv == nil {
		// WebView2 runtime missing: fall back to the default browser.
		_ = OpenURL(url)
		messageBox("Loomfly", s.m.L("webview2Missing"), 0x40)
		return
	}
	defer wv.Destroy()
	// Keep the native background in the current theme's colour (visible for a frame while resizing).
	if bg, ok := wv.(interface{ SetBackground(uint32) }); ok {
		s.onLook.Store(func(theme, style string) {
			c := splashColor(theme, style)
			wv.Dispatch(func() { bg.SetBackground(c); paintTitleBar(uintptr(wv.Window()), c) })
		})
		defer s.onLook.Store(func(string, string) {})
	}
	hwnd := uintptr(wv.Window())
	paintTitleBar(hwnd, splashColor(s.m.settings.Theme, s.m.settings.Style))

	// Minimum size uses the window's real DPI when available (per-monitor aware).
	if procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(hwnd); d > 0 {
			minW, minH = clamp(640*int32(d)/96, 320, waW), clamp(400*int32(d)/96, 240, waH)
		}
	}
	wv.SetSize(int(minW), int(minH), webview2.HintMin)

	// Persist window placement while the app runs (cheap poll; the window has no resize hook here).
	stop := make(chan struct{})
	go func() {
		last := saved
		tk := time.NewTicker(1500 * time.Millisecond)
		defer tk.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tk.C:
				if ic, _, _ := procIsIconic.Call(hwnd); ic != 0 {
					continue
				}
				zoomed, _, _ := procIsZoomed.Call(hwnd)
				st := last
				st.Maximized = zoomed != 0
				if zoomed == 0 {
					var r rect
					if ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
						continue
					}
					st.X, st.Y, st.W, st.H = r.Left, r.Top, r.Right-r.Left, r.Bottom-r.Top
				}
				if st != last && st.W > 0 && st.H > 0 {
					_ = writeJSON(statePath, st)
					last = st
				}
			}
		}
	}()
	defer close(stop)

	s.onMinimize = func() { wv.Dispatch(func() { procShowWindow.Call(hwnd, 6) }) } // SW_MINIMIZE
	// Like its X button: Terminate alone would leave a dead window on screen.
	s.onClose = func() { wv.Destroy() }
	s.onFocus = func() {
		wv.Dispatch(func() {
			if r, _, _ := procIsIconic.Call(hwnd); r != 0 {
				procShowWindow.Call(hwnd, 9) // SW_RESTORE
			}
			procSetForeground.Call(hwnd)
		})
	}
	if s.updated != "" {
		// Restarted by an update: Windows doesn't let it take the focus by itself and would open it behind
		// whatever is there. Being topmost for an instant brings it in front.
		const noMoveNoSize = 0x0001 | 0x0002
		procSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, noMoveNoSize) // HWND_TOPMOST
		procSetWindowPos.Call(hwnd, ^uintptr(1), 0, 0, 0, 0, noMoveNoSize) // HWND_NOTOPMOST
		procSetForeground.Call(hwnd)
	}
	win.Store(&wv)
	wv.Navigate(url)
	wv.Run()
}

// rescuer does what rescue decides (rescue.go).
type rescuer struct {
	mu   sync.Mutex
	r    rescue
	s    *Server
	win  *atomic.Pointer[webview2.WebView]
	url  string
	slow bool
}

func (x *rescuer) run(stop <-chan struct{}) {
	tk := time.NewTicker(time.Second)
	defer tk.Stop()
	var seen int64
	for {
		select {
		case <-stop:
			return
		case <-tk.C:
		}
		x.mu.Lock()
		if n := x.s.pageUp.Load(); n != seen {
			seen = n
			x.r.pageUp()
		}
		why := "the page doesn't load"
		if x.r.asking() {
			why = "the page doesn't answer"
		}
		do := x.r.tick()
		if x.r.asking() {
			x.ui(func(w webview2.WebView) { w.Eval("api.get('/api/page/alive')") })
		}
		if slow := x.r.slow(); slow != x.slow {
			x.slow = slow
			title := appTitle
			if slow {
				title = "Loomfly · " + x.s.m.L("windowSlow")
				windowLog("the page is taking long")
			}
			x.ui(func(w webview2.WebView) { w.SetTitle(title) })
		}
		x.mu.Unlock()
		x.do(do, why)
	}
}

func (x *rescuer) failed(kind int) {
	x.mu.Lock()
	do := x.r.failed(kind)
	x.mu.Unlock()
	why := map[int]string{failBrowser: "the browser has ended", failRenderer: "the page has crashed", failHung: "the page doesn't answer"}[kind]
	if why == "" {
		why = "a helper of the browser has failed"
	}
	windowLog("%s (%d)", why, kind)
	x.do(do, why)
}

func (x *rescuer) ui(f func(webview2.WebView)) {
	if w := x.win.Load(); w != nil {
		(*w).Dispatch(func() { f(*w) })
	}
}

func (x *rescuer) do(what int, why string) {
	switch what {
	case rescueReload:
		windowLog("reloading: %s", why)
		x.ui(func(w webview2.WebView) {
			if r, ok := w.(interface{ Reload() }); ok {
				r.Reload()
			}
		})
	case rescueRestart, rescueGiveUp:
		x.s.m.op.Lock() // what is being installed ends first; it isn't released, as this process ends
		if what == rescueGiveUp {
			windowLog("giving up: %s", why)
			_ = os.Remove(filepath.Join(x.s.m.dataDir, "instance.json"))
			fatal(x.s.m.L("windowBroken") + "\n\n" + filepath.Join(x.s.m.dataDir, "loomfly.log"))
		}
		windowLog("starting again: %s", why)
		_ = os.Remove(filepath.Join(x.s.m.dataDir, "instance.json")) // or the new one would only call this one
		exe, err := ownExe()
		if err == nil {
			err = exec.Command(exe, argRescued+strconv.Itoa(x.r.level+1)).Start()
		}
		if err != nil {
			fatal(err.Error())
		}
		os.Exit(0)
	}
}

// paintTitleBar gives the title bar the page's colour, with text and buttons that read on it. Windows 11
// only: older versions ignore the attributes they don't know and keep their usual bar.
func paintTitleBar(hwnd uintptr, rgb uint32) {
	if procDwmSetWindowAttribute.Find() != nil {
		return
	}
	set := func(attr uintptr, v uint32) {
		_, _, _ = procDwmSetWindowAttribute.Call(hwnd, attr, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	}
	r, g, b := (rgb>>16)&0xff, (rgb>>8)&0xff, rgb&0xff
	dark, text := uint32(1), uint32(0xd8d2d0)
	if r*3+g*6+b > 1280 { // a light background (weighted, out of 2550)
		dark, text = 0, 0x3a3230
	}
	const useImmersiveDarkMode, captionColor, textColor = 20, 35, 36
	set(useImmersiveDarkMode, dark)
	set(captionColor, r|g<<8|b<<16) // COLORREF is 0x00BBGGRR
	set(textColor, text)
}

// splashColor is the page background of the saved theme and style (0xRRGGBB), shown by the native
// window and by WebView2 while the page loads. Keep in step with --bg in web/app.css and styles.css.
func splashColor(theme, style string) uint32 {
	silk := theme == "silk"
	bg := map[string][2]uint32{
		"aguja":      {0x060608, 0xf2ece3},
		"encaje":     {0x0b070b, 0xfbf6f5},
		"sangreazul": {0x020812, 0xf1ede6},
		"grimm":      {0x0b0405, 0xf7efe6},
		"eclipse":    {0x030304, 0xfbf7ec},
		"capullo":    {0x070914, 0xeef0ee},
		"acero":      {0x080b10, 0xe9ecee},
	}
	c, ok := bg[style]
	if !ok {
		c = [2]uint32{0x07070a, 0xf2ece3}
	}
	if silk {
		return c[1]
	}
	return c[0]
}
