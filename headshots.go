package main

import (
	"bytes"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

var headshotPath = regexp.MustCompile(`^/headshots/([0-9]{4,9})\.png$`)
var photoRequests = make(chan struct{}, 5)

// Small, lazy-loaded portraits. Cache in the user's cache directory, not in the release.
func (a *App) headshot(w http.ResponseWriter, r *http.Request) {
	match := headshotPath.FindStringSubmatch(r.URL.Path)
	if r.Method != "GET" || match == nil {
		http.NotFound(w, r)
		return
	}
	dir := filepath.Join(filepath.Dir(a.scores.dir), "headshots")
	name := match[1] + ".png"
	path := filepath.Join(dir, name)
	send := func(b []byte) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "private, max-age=86400")
		w.Write(b)
	}
	old, _ := os.ReadFile(path)
	if st, err := os.Stat(path); err == nil && len(old) > 0 && time.Since(st.ModTime()) < 7*24*time.Hour {
		send(old)
		return
	}
	select {
	case photoRequests <- struct{}{}:
		defer func() { <-photoRequests }()
	case <-r.Context().Done():
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), "GET", "https://cdn.nba.com/headshots/nba/latest/260x190/"+name, nil)
	if err == nil {
		req.Header.Set("User-Agent", "Mozilla/5.0")
		if res, err := nbaClient.Do(req); err == nil {
			defer res.Body.Close()
			if res.StatusCode == http.StatusOK {
				b, e := io.ReadAll(io.LimitReader(res.Body, 512<<10))
				cfg, decodeErr := png.DecodeConfig(bytes.NewReader(b))
				if e == nil && decodeErr == nil && cfg.Width == 260 && cfg.Height == 190 {
					if os.MkdirAll(dir, 0700) == nil {
						if f, e := os.CreateTemp(dir, "portrait-*"); e == nil {
							defer os.Remove(f.Name())
							_, e = f.Write(b)
							if f.Close() == nil && e == nil {
								os.Rename(f.Name(), path)
							}
						}
					}
					send(b)
					return
				}
			}
		}
	}
	if len(old) > 0 {
		send(old)
		return
	}
	http.NotFound(w, r)
}
