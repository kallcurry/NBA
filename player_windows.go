package main

import (
	"os"
	"path/filepath"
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
	hwnd, _, _ := ui.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), 0x00CF0000, 0x80000000, 0, 980, 590, 0, 0, 0, 0)
	if hwnd == 0 {
		return
	}
	view := edge.NewChromium()
	cache, e := os.UserCacheDir()
	if e != nil {
		return
	}
	view.DataPath = filepath.Join(cache, "Courtside", "Player")
	view.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	if !view.Embed(hwnd) {
		return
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
			if a != 1 {
				view.Resize()
			}
		}
		r, _, _ := call.Call(original, w, uintptr(msg), a, b)
		return r
	})
	original, _, _ = ui.NewProc("SetWindowLongPtrW").Call(hwnd, ^uintptr(3), proc)
	if original == 0 {
		return
	}
	ui.NewProc("ShowWindow").Call(hwnd, 5)
	view.Resize()
	view.Init(playerHint)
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
