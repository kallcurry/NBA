package main

import (
	webview "github.com/jchv/go-webview2"
	"log"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var controls = syscall.NewLazyDLL("comctl32.dll")
var nextProc = controls.NewProc("DefSubclassProc")
var zoomed = user.NewProc("IsZoomed")

type rect struct{ Left, Top, Right, Bottom int32 }
type monitor struct {
	Size         uint32
	Bounds, Work rect
	Flags        uint32
}

// Keep native sizing, Snap and taskbar behavior but paint the entire client area.
func frameProc(hwnd, msg, wp, lp, id, ctx uintptr) uintptr {
	if msg == 0x83 && wp != 0 { // WM_NCCALCSIZE
		if z, _, _ := zoomed.Call(hwnd); z != 0 {
			m, _, _ := user.NewProc("MonitorFromWindow").Call(hwnd, 2)
			var info monitor
			info.Size = uint32(unsafe.Sizeof(info))
			if ok, _, _ := user.NewProc("GetMonitorInfoW").Call(m, uintptr(unsafe.Pointer(&info))); ok != 0 {
				*(*rect)(unsafe.Pointer(lp)) = info.Work
			}
		}
		return 0
	}
	result, _, _ := nextProc.Call(hwnd, msg, wp, lp)
	return result
}
func window(url string) {
	dir, _ := os.UserCacheDir()
	w := webview.NewWithOptions(webview.WebViewOptions{DataPath: filepath.Join(dir, "Courtside", "WebView2"), AutoFocus: true, WindowOptions: webview.WindowOptions{Title: "场边", Width: 1320, Height: 836, Center: true}})
	if w == nil {
		log.Fatal("WebView2 unavailable")
	}
	defer w.Destroy()
	w.SetSize(960, 640, webview.HintMin)
	hwnd := uintptr(w.Window())
	proc := syscall.NewCallback(frameProc)
	if ok, _, err := controls.NewProc("SetWindowSubclass").Call(hwnd, proc, 1, 0); ok == 0 {
		log.Fatal(err)
	}
	set := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if set.Find() == nil {
		for _, style := range [][2]uint32{{20, 1}, {34, 0xfffffffe}, {35, 0x150c08}} {
			set.Call(hwnd, uintptr(style[0]), uintptr(unsafe.Pointer(&style[1])), 4)
		}
	}
	user.NewProc("SetWindowPos").Call(hwnd, 0, 0, 0, 0, 0, 0x37)
	actions := map[string]uintptr{"csMin": 0xf020, "csClose": 0xf060, "move": 0xf012, "w": 0xf001, "e": 0xf002, "n": 0xf003, "nw": 0xf004, "ne": 0xf005, "s": 0xf006, "sw": 0xf007, "se": 0xf008}
	if err := w.Bind("csFrame", func(name string) bool {
		z, _, _ := zoomed.Call(hwnd)
		cmd := actions[name]
		if name == "csMax" {
			cmd = 0xf030
			if z != 0 {
				cmd = 0xf120
			}
		}
		if cmd != 0 {
			w.Dispatch(func() {
				user.NewProc("ReleaseCapture").Call()
				user.NewProc("PostMessageW").Call(hwnd, 0x112, cmd, 0)
			})
		}
		return z != 0
	}); err != nil {
		log.Fatal(err)
	}
	w.Navigate(url)
	w.Run()
}
