package main

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

func playClip(url string) {
	runtime.LockOSThread()
	ui := windows.NewLazySystemDLL("user32.dll")
	class, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString("场边 · 精彩回放")
	// CW_USEDEFAULT is only valid for overlapped windows. Give a popup real desktop coordinates.
	width, _, _ := ui.NewProc("GetSystemMetrics").Call(0)
	height, _, _ := ui.NewProc("GetSystemMetrics").Call(1)
	w, h := min(width, uintptr(960)), min(height, uintptr(540))
	hwnd, _, _ := ui.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), 0x80030000, (width-w)/2, (height-h)/2, w, h, 0, 0, 0, 0)
	if hwnd == 0 {
		return
	}
	view := edge.NewChromium()
	if !indexing {
		view.AdditionalBrowserArgs = []string{"--autoplay-policy=no-user-gesture-required", "--disable-backgrounding-occluded-windows", "--disable-features=CalculateNativeWinOcclusion"}
	}
	sample := regexp.MustCompile(`^frames:[0-9]{1,5}:[0-9]{1,5}:[0-9]{1,8}$`)
	test := os.Getenv("COURTSIDE_PLAYBACK_TEST") == "1"
	view.MessageCallback = func(command string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		post := ui.NewProc("PostMessageW")
		if indexing && len(command) > 8 && command[:8] == "catalog:" {
			if len(command) < 262144 {
				_, _ = os.Stdout.WriteString(command)
			}
			post.Call(hwnd, 16, 0, 0)
			return
		}
		if test && (sample.MatchString(command) || len(command) < 600 && len(command) > 5 && command[:5] == "diag:") {
			str, _ := windows.UTF16PtrFromString(command)
			ui.NewProc("SetWindowTextW").Call(hwnd, uintptr(unsafe.Pointer(str)))
		}
		switch command {
		case "close":
			post.Call(hwnd, 16, 0, 0)
		case "min":
			ui.NewProc("ShowWindow").Call(hwnd, 6)
		case "max":
			state, _, _ := ui.NewProc("IsZoomed").Call(hwnd)
			if state == 0 {
				ui.NewProc("ShowWindow").Call(hwnd, 3)
			} else {
				ui.NewProc("ShowWindow").Call(hwnd, 9)
			}
		case "move":
			ui.NewProc("ReleaseCapture").Call()
			post.Call(hwnd, 0x112, 0xf012, 0)
		}
	}
	cache, e := os.UserCacheDir()
	if e != nil {
		return
	}
	view.DataPath = filepath.Join(cache, "Courtside", "Player")
	view.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	if !view.Embed(hwnd) {
		return
	}
	view.SetBackgroundColour(8, 13, 23, 255)
	gdi := windows.NewLazySystemDLL("gdi32.dll")
	round := func(width, height uintptr, maximized bool) {
		var region uintptr
		if !maximized {
			dpi, _, _ := ui.NewProc("GetDpiForWindow").Call(hwnd)
			diameter := 40 * dpi / 96
			region, _, _ = gdi.NewProc("CreateRoundRectRgn").Call(0, 0, width+1, height+1, diameter, diameter)
		}
		ok, _, _ := ui.NewProc("SetWindowRgn").Call(hwnd, region, 1)
		if ok == 0 && region != 0 {
			gdi.NewProc("DeleteObject").Call(region)
		}
	}
	var original uintptr
	call := ui.NewProc("CallWindowProcW")
	proc := windows.NewCallback(func(w uintptr, msg uint32, a, b uintptr) uintptr {
		switch msg {
		case 16:
			ui.NewProc("DestroyWindow").Call(w)
			return 0
		case 2:
			ui.NewProc("PostQuitMessage").Call(0)
			return 0
		case 5:
			if a == 1 {
				_ = view.Hide()
			} else {
				_ = view.Show()
				view.Resize()
				round(b&65535, b>>16, a == 2)
			}
		}
		r, _, _ := call.Call(original, w, uintptr(msg), a, b)
		return r
	})
	original, _, _ = ui.NewProc("SetWindowLongPtrW").Call(hwnd, ^uintptr(3), proc)
	if original == 0 {
		return
	}
	if !indexing {
		ui.NewProc("ShowWindow").Call(hwnd, 5)
		_ = view.Show()
		view.Focus()
	}
	view.Resize()
	round(w, h, false)
	view.Init(playerScript())
	view.Navigate(url)
	get, translate, dispatch := ui.NewProc("GetMessageW"), ui.NewProc("TranslateMessage"), ui.NewProc("DispatchMessageW")
	var msg [8]uintptr
	for {
		p := uintptr(unsafe.Pointer(&msg[0]))
		n, _, _ := get.Call(p, 0, 0, 0)
		if int32(n) <= 0 {
			break
		}
		translate.Call(p)
		dispatch.Call(p)
	}
	runtime.KeepAlive(view)
}

func roundMainWindow() {}
