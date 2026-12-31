package main

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	_ "modernc.org/sqlite"
)

//go:embed all:frontend/dist
var files embed.FS

//go:embed frontend/public/icon.png
var icon []byte

type App struct {
	liveURL string
	ctx     context.Context
	scores  *feed
}

func (a *App) Board(date string) (Board, error) {
	day, err := time.ParseInLocation(time.DateOnly, date, beijing)
	if err != nil || day.Year() < 1 {
		return Board{}, errors.New("invalid day")
	}
	return a.scores.board(day), nil
}

var channels = map[string]string{"nba": "https://www.nba.com/watch/", "qq": "https://sports.qq.com/nba/"}

func (a *App) OpenChannel(id string) error {
	target, ok := channels[id]
	if !ok {
		return errors.New("unknown channel")
	}
	return runtime.ClipboardSetText(a.ctx, target)
}

// Keep the diagnostic HTTP endpoint separate from the native app.
func (a *App) serve(assets fs.FS) error {
	const host = "127.0.0.1:45327"
	mux := http.NewServeMux()
	mux.HandleFunc("GET /headshots/", a.headshot)
	mux.HandleFunc("GET /artwork/", a.artwork)
	mux.Handle("GET /", http.FileServer(http.FS(assets)))
	mux.HandleFunc("GET /api/recap/{slug}", func(w http.ResponseWriter, r *http.Request) {
		report, e := a.Recap(r.PathValue("slug"))
		if e != nil {
			http.Error(w, "recap unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(report)
	})
	mux.HandleFunc("GET /api/team/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		team, e := a.Profile(id)
		if e != nil {
			http.Error(w, "team unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(team)
	})
	mux.HandleFunc("GET /api/live", a.stream)
	mux.HandleFunc("GET /api/story", a.readHTTP)
	mux.HandleFunc("GET /api/media", func(w http.ResponseWriter, r *http.Request) {
		m, e := a.Magazine()
		if e != nil {
			http.Error(w, "media unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(m)
	})
	mux.HandleFunc("GET /api/board", func(w http.ResponseWriter, r *http.Request) {
		board, err := a.Board(r.URL.Query().Get("date"))
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(board)
	})
	server := http.Server{Addr: host, ReadHeaderTimeout: 4 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "invalid host", 403)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' ws://127.0.0.1:45327; img-src 'self' https://cdn.nba.com https://img.nba.cn https://tu.duoduocdn.com https://vpic-cover.puui.qpic.cn data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
		mux.ServeHTTP(w, r)
	})}
	fmt.Println("http://" + host)
	return server.ListenAndServe()
}

func openStore(dir string) (*sql.DB, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "scores.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec("PRAGMA busy_timeout=3000; CREATE TABLE IF NOT EXISTS stories(link TEXT PRIMARY KEY,payload BLOB NOT NULL,saved INTEGER NOT NULL); DELETE FROM stories WHERE saved < unixepoch()-604800; CREATE TABLE IF NOT EXISTS recaps(id TEXT PRIMARY KEY, payload BLOB NOT NULL); CREATE TABLE IF NOT EXISTS profiles(id INTEGER PRIMARY KEY, payload BLOB NOT NULL); CREATE TABLE IF NOT EXISTS scores(day TEXT PRIMARY KEY, payload BLOB NOT NULL); DELETE FROM scores WHERE day < date('now','-45 days')")
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func main() {
	headless := flag.Bool("serve", false, "serve diagnostic UI on loopback")
	clip := flag.String("clip", "", "open a Courtside video")
	catalog := flag.Bool("video-index", false, "read official video cards")
	flag.Parse()
	if *catalog {
		indexing = true
		playClip(cnCenter)
		return
	}
	if *clip != "" {
		if url := videoURL(*clip); url != "" {
			playClip(url)
		}
		return
	}
	defer stopVideo()
	dir, err := os.UserCacheDir()
	if err != nil {
		log.Fatal(err)
	}
	dir = filepath.Join(dir, "Courtside")
	cache := filepath.Join(dir, "scores")
	db, err := openStore(cache)
	if err != nil {
		log.Print(err)
	} else {
		defer db.Close()
	}
	app := &App{scores: &feed{sources: &sources{get: publicData}, dir: cache, db: db, fetch: fetchDay, cache: map[string]snapshot{}}}
	app.scores.shared = openShared()
	if app.scores.shared != nil {
		defer app.scores.shared.client.Close()
	}
	assets, err := fs.Sub(files, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}
	if *headless {
		log.Fatal(app.serve(assets))
	}
	stop := app.startStream()
	defer stop()
	images := http.NewServeMux()
	images.HandleFunc("GET /headshots/", app.headshot)
	images.HandleFunc("GET /artwork/", app.artwork)
	err = wails.Run(&options.App{
		Title: "Courtside", Width: 1320, Height: 836, MinWidth: 960, MinHeight: 640,
		Frameless: true, BackgroundColour: options.NewRGBA(8, 12, 21, 0),
		AssetServer: &assetserver.Options{Assets: assets, Handler: images},
		OnStartup:   func(ctx context.Context) { app.ctx = ctx },
		OnDomReady:  func(context.Context) { roundMainWindow() },
		Bind:        []interface{}{app},
		Linux:       &linux.Options{Icon: icon, ProgramName: "courtside", WindowIsTranslucent: true, WebviewGpuPolicy: linux.WebviewGpuPolicyOnDemand},
		Windows:     &windows.Options{Theme: windows.Dark, WebviewIsTransparent: true, WebviewUserDataPath: filepath.Join(dir, "WebView2"), DisablePinchZoom: true},
	})
	if err != nil {
		log.Fatal(err)
	}
}
