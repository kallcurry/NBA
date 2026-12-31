package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

func parseStory(page []byte, link string) (string, error) {
	_, body, _ := bytes.Cut(page, []byte(`id="__NEXT_DATA__"`))
	_, body, _ = bytes.Cut(body, []byte(">"))
	body, _, _ = bytes.Cut(body, []byte("</script>"))
	var data struct {
		Props struct {
			PageProps struct {
				Article struct{ ContentText, Permalink string }
			}
		}
	}
	if json.Unmarshal(body, &data) != nil {
		return "", unavailable
	}
	art := data.Props.PageProps.Article
	if strings.TrimSuffix(art.Permalink, "/") != strings.TrimSuffix(link, "/") || strings.TrimSpace(art.ContentText) == "" {
		return "", unavailable
	}
	return html.UnescapeString(strings.TrimSpace(art.ContentText)), nil
}
func (a *App) ReadStory(link string) (string, error) {
	if !official.MatchString(link) || !strings.Contains(link, "/news/") {
		return "", unavailable
	}
	raw, e := publicData(link)
	if e == nil {
		if text, err := parseStory(raw, link); err == nil {
			a.cacheStory(link, []byte(text))
			return text, nil
		}
	}
	if text := a.savedStory(link); len(text) > 0 {
		return string(text), nil
	}
	return "", unavailable
}
func (a *App) cacheStory(link string, raw []byte) {
	if a.scores != nil && a.scores.db != nil {
		_, _ = a.scores.db.Exec("INSERT OR REPLACE INTO stories(link,payload,saved) VALUES(?,?,unixepoch())", link, raw)
	}
}
func (a *App) savedStory(link string) []byte {
	var raw []byte
	if a.scores != nil && a.scores.db != nil {
		_ = a.scores.db.QueryRow("SELECT payload FROM stories WHERE link=? AND saved >= unixepoch()-604800", link).Scan(&raw)
	}
	return raw
}
func (a *App) readHTTP(w http.ResponseWriter, r *http.Request) {
	body, e := a.ReadStory(r.URL.Query().Get("link"))
	if e != nil {
		http.Error(w, "unavailable", 503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(body)
}

var qqVideo = regexp.MustCompile(`^https://v\.qq\.com/x/page/([a-zA-Z0-9]{11})\.html$`)

func videoURL(link string) string {
	if cnArticle.MatchString(link) {
		return link
	}

	if !official.MatchString(link) || !strings.Contains(link, "/watch/video/") {
		return ""
	}
	return strings.Replace(link, "/watch/video/", "/watch/embed/", 1)
}

// The player runs as a separate instance of our executable without Wails bindings.
var player struct {
	sync.Mutex
	stop context.CancelFunc
}

func stopVideo() {
	player.Lock()
	defer player.Unlock()
	if player.stop != nil {
		player.stop()
	}
}
func (a *App) OpenStory(link string) error { return a.OpenClip(Story{Link: link}) }
func (a *App) OpenClip(v Story) error {
	link := v.Link
	if qqVideo.MatchString(link) {
		link = ""
		for _, candidate := range chinaCards() {
			if sameEdition(candidate, v) {
				link = candidate.Link
				v = candidate
				break
			}
		}
	}

	if videoURL(link) == "" {
		return errors.New("invalid video")
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	player.Lock()
	defer player.Unlock()
	if player.stop != nil {
		player.stop()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, exe, "-clip", link)
	env := os.Environ()
	if t, err := time.Parse("04:05", v.Duration); err == nil {
		env = append(env, "COURTSIDE_SECONDS="+strconv.Itoa(t.Minute()*60+t.Second()))
	}
	if alt := v.Alternative; cnArticle.MatchString(link) && official.MatchString(alt) && videoURL(alt) != "" {
		env = append(env, "COURTSIDE_ALTERNATIVE="+videoURL(alt))
	}
	cmd.Env = env
	if os.Getenv("COURTSIDE_PLAYBACK_TEST") == "1" {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	if e = cmd.Start(); e != nil {
		cancel()
		return e
	}
	player.stop = cancel
	go func() { _ = cmd.Wait(); cancel() }()
	return nil
}

//go:embed player_controls.js
var controls string

//go:embed player_start.js
var startScript string

func playerScript() string {
	alt := os.Getenv("COURTSIDE_ALTERNATIVE")
	if !official.MatchString(strings.Replace(alt, "/watch/embed/", "/watch/video/", 1)) || !strings.Contains(alt, "/watch/embed/") {
		alt = ""
	}
	target, _ := json.Marshal(alt)
	seconds, _ := strconv.Atoi(os.Getenv("COURTSIDE_SECONDS"))
	script := strings.NewReplacer("__ALTERNATIVE__", string(target), "__DURATION__", strconv.Itoa(seconds)).Replace(startScript) + ";" + controls
	if indexing {
		return indexScript
	}
	if os.Getenv("COURTSIDE_PLAYBACK_TEST") != "1" {
		return script
	}
	return script + ";" + `(()=>{
 if (window!==top) return
 setInterval(()=>{
 const samples=[...document.querySelectorAll('video')].map(v=>{
 const frames=v.getVideoPlaybackQuality().totalVideoFrames
 if(window.chrome?.webview&&!v.paused&&frames>0&&document.documentElement.hasAttribute('data-court-playing'))window.chrome.webview.postMessage(['frames',Math.round(v.duration),Math.floor(v.currentTime),frames].join(':'))
 return [v.currentTime,v.duration,v.videoWidth,frames,v.paused,v.readyState,v.error?.code,v.networkState,v.muted]
 })
 if(window.chrome?.webview && !document.documentElement.hasAttribute('data-court-playing')){
 const v=document.querySelector('video')
 window.chrome.webview.postMessage('diag:'+JSON.stringify(samples)+':'+String(v?.muted)+':'+String(v?.error?.code)+':'+JSON.stringify([document.visibilityState,document.querySelector('[aria-label="play" i]')?.className,document.querySelector('video')?.parentElement?.className,[...document.querySelectorAll('[aria-label="play" i]')].slice(0,4).map(el=>[el.tagName,el.offsetWidth,el.parentElement.className?.slice?.(0,40)]),document.querySelector('video')?.outerHTML.slice(0,40)]))
 }
 console.log("CS-MEDIA "+JSON.stringify(samples))
 },2000)
})()`
}
