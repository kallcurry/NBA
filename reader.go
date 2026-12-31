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
	"strings"
	"sync"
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
	if regexp.MustCompile(`^https://china[.]nba[.]cn/article/[0-9]{16}package main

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
	"strings"
	"sync"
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
	).MatchString(link)|| link == "https://china.nba.cn/videos" {
		return link
	}
	if m := qqVideo.FindStringSubmatch(link); m != nil {
		return "https://v.qq.com/txp/iframe/player.html?vid=" + m[1]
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
func (a *App) OpenStory(link string) error {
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

func playerScript() string {
	if os.Getenv("COURTSIDE_PLAYBACK_TEST") != "1" {
		return playerHint + ";" + controls
	}
	return playerHint + ";" + controls + ";" + `(()=>{
 if (window!==top) return
 let started=false,clicked=false
 setInterval(()=>{
 if(window.chrome?.webview && location.hostname==="v.qq.com" && !clicked){
 const play=document.querySelector('.txp_btn_play.play_btn_play')
 if(play){clicked=true;play.click()}
 window.chrome.webview.postMessage('frames:0:0:'+(clicked?1:0))
 }
 const samples=[...document.querySelectorAll('video')].map(v=>{
 const frames=v.getVideoPlaybackQuality().totalVideoFrames
 if(window.chrome?.webview && location.hostname==="v.qq.com"){
 if(clicked&&!started&&v.paused&&!v.ended){started=true;v.muted=true;v.play().catch(()=>{started=false})}
 if(!v.paused&&frames>0)window.chrome.webview.postMessage(['frames',Math.round(v.duration),Math.floor(v.currentTime),frames].join(':'))
 }
 return [v.currentTime,v.duration,v.videoWidth,frames,v.paused]
 })
 if(window.chrome?.webview){
 const v=document.querySelector('video')
 if(location.host==='china.nba.cn'&&v&&v.paused&&!v.ended){v.muted=true;v.play().catch(()=>{})}
 window.chrome.webview.postMessage('diag:'+document.createElement('video').canPlayType('video/mp4; codecs="avc1.42E01E"')+':'+JSON.stringify(samples)+':'+document.body?.innerText.slice(0,105).replace(/\s/g,' '))
 }
 console.log("CS-MEDIA "+JSON.stringify(samples))
 },2000)
})()`
}

// Keep official controls and consent accessible. A long load should not strand the user.
const playerHint = `(()=>{
 if(window.top!==window||!['www.nba.com','v.qq.com'].includes(location.hostname))return;
 setTimeout(()=>{
 const ready=()=>Array.from(document.querySelectorAll('video')).some(v=>v.readyState>=1);
 if(ready()||!document.body)return;
 const n=document.createElement('div');
 n.style.cssText='position:fixed;bottom:20px;left:50%;transform:translateX(-50%);border-radius:20px;padding:14px 20px;background:#102037;color:white;font:16px system-ui;z-index:2147483646;display:flex;align-items:center;gap:14px;white-space:nowrap';
 n.textContent='视频加载较慢，请检查网络或播放权限';
 for(const label of ['重试','关闭提示']){
 const b=document.createElement('button');b.textContent=label;
 b.style.cssText='border:0;border-radius:16px;padding:7px 14px;cursor:pointer;background:#cae7ff;color:#102037';
 b.onclick=()=>label==='重试'?location.reload():n.remove();
 n.appendChild(b);
 }
 document.body.appendChild(n);
 const timer=setInterval(()=>{if(ready()||!n.isConnected){n.remove();clearInterval(timer)}},1000);
 },18000)
})()`
