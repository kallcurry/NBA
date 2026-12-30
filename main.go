package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

//go:embed web
var assets embed.FS

func main() {
	runtime.LockOSThread()
	headless := flag.Bool("serve", false, "run without a desktop window")
	flag.Parse()
	dir, err := os.UserCacheDir()
	if err != nil {
		log.Fatal(err)
	}
	dir = filepath.Join(dir, "Courtside", "scores")
	if err = os.MkdirAll(dir, 0700); err != nil {
		log.Fatal(err)
	}
	service := &feed{dir: dir, fetch: fetchDay, cache: make(map[string]snapshot)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /open/{platform}", openWatch)
	files, _ := fs.Sub(assets, "web")
	mux.Handle("GET /", http.FileServer(http.FS(files)))
	mux.HandleFunc("GET /api/board", func(w http.ResponseWriter, r *http.Request) {
		day, err := time.ParseInLocation(time.DateOnly, r.URL.Query().Get("date"), beijing)
		if err != nil || time.Since(day).Abs() > 40*24*time.Hour {
			http.Error(w, "invalid day", 400)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(service.board(day))
	})
	l, err := net.Listen("tcp4", "127.0.0.1:45327")
	if err != nil {
		log.Fatal(err)
	}
	base := "http://" + l.Addr().String()
	server := &http.Server{ReadHeaderTimeout: 4 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != l.Addr().String() {
			http.Error(w, "invalid host", 403)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' https://cdn.nba.com data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
		mux.ServeHTTP(w, r)
	})}
	fmt.Println(base)
	if *headless {
		log.Fatal(server.Serve(l))
	}
	go server.Serve(l)
	defer server.Close()
	window(base)
}
func openWatch(w http.ResponseWriter, r *http.Request) {
	target := map[string]string{"nba": "https://www.nba.com/watch/", "qq": "https://sports.qq.com/nba/"}[r.PathValue("platform")]
	if target == "" || r.Header.Get("X-Courtside") != "1" || r.Header.Get("Origin") != "http://"+r.Host {
		http.Error(w, "denied", 403)
		return
	}
	command := exec.Command("xdg-open", target)
	if runtime.GOOS == "windows" {
		command = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", target)
	}
	if err := command.Start(); err != nil {
		http.Error(w, "open failed", 500)
		return
	}
	go command.Wait()
	w.WriteHeader(204)
}
