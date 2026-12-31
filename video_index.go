package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed video_index.js
var indexScript string

const cnCenter = "https://china.nba.cn/videos"

var cnArticle = regexp.MustCompile(`^https://china\.nba\.cn/article/([0-9]{12})[0-9]{4}$`)
var videoIndex struct {
	sync.Mutex
	at    time.Time
	cards []Story
}
var indexing bool

func parseCards(raw []byte) []Story {
	var cards []Story
	if len(raw) > 256<<10 || json.Unmarshal(raw, &cards) != nil {
		return nil
	}
	out := []Story{}
	seen := map[string]bool{}
	for _, c := range cards {
		id := cnArticle.FindStringSubmatch(c.Link)
		if id == nil || seen[c.Link] || c.Title == "" || len(c.Title) > 360 {
			continue
		}
		date, e := time.ParseInLocation("060102150405", id[1], beijing)
		if e != nil {
			continue
		}
		seen[c.Link] = true
		v := Story{Title: c.Title, Link: c.Link, Source: "NBA 中国", Date: date.UTC().Format(time.RFC3339), Kind: "高光"}
		if strings.HasPrefix(c.Image, "https://img.nba.cn/") {
			v.Image = c.Image
		}
		if _, err := time.Parse("04:05", c.Duration); err == nil {
			v.Duration = c.Duration
		}
		switch {
		case strings.Contains(c.Title, "十佳球"):
			v.Kind = "十佳球"
			v.PlayDate = date.AddDate(0, 0, -1).Format(time.DateOnly)
		case strings.Contains(c.Title, "全场集锦") || strings.Contains(c.Title, "精华纯享"):
			v.Kind = "集锦"
		case v.Duration == "":
			continue
		}
		out = append(out, v)
	}
	return out
}

// The isolated browser reads only public card metadata. No video URLs or cookies are copied.
func chinaCards() []Story {
	videoIndex.Lock()
	defer videoIndex.Unlock()
	if time.Since(videoIndex.at) < 105*time.Second {
		return videoIndex.cards
	}
	exe, e := os.Executable()
	if e != nil || strings.HasSuffix(exe, ".test") || strings.HasSuffix(exe, ".test.exe") {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 11*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-video-index")
	raw, _ := cmd.Output()
	if i := bytes.Index(raw, []byte("catalog:")); i >= 0 {
		raw = raw[i+8:]
	}
	if cards := parseCards(raw); len(cards) > 0 {
		videoIndex.cards = cards
		videoIndex.at = time.Now()
	}
	return videoIndex.cards
}

var scorePair = regexp.MustCompile(`([0-9]{2,3})\s*[-–]\s*([0-9]{2,3})`)
var statLine = regexp.MustCompile(`([\p{Han}·]+)([0-9]+)分`)

func sameEdition(cn, other Story) bool {
	if cn.Kind != other.Kind || !cnArticle.MatchString(cn.Link) {
		return false
	}
	if cn.Kind == "十佳球" && other.PlayDate != "" {
		return cn.PlayDate != "" && cn.PlayDate == other.PlayDate
	}
	a, e1 := time.Parse(time.RFC3339, cn.Date)
	b, e2 := time.Parse(time.RFC3339, other.Date)
	if e1 != nil || e2 != nil || a.In(beijing).Format(time.DateOnly) != b.In(beijing).Format(time.DateOnly) {
		return false
	}
	if cn.Kind == "十佳球" {
		return strings.Contains(other.Title, "十佳球")
	}
	teams := map[int]bool{}
	for name, id := range cnTeams {
		if strings.Contains(cn.Title, name) && strings.Contains(other.Title, name) {
			teams[id] = true
		}
	}
	if cn.Kind == "高光" {
		stat := statLine.FindStringSubmatch(other.Title)
		return len(teams) > 0 && stat != nil && len([]rune(stat[1])) >= 2 && strings.Contains(cn.Title, stat[1]) && strings.Contains(strings.ReplaceAll(cn.Title, " ", ""), stat[2]+"分")
	}
	x, y := scorePair.FindStringSubmatch(cn.Title), scorePair.FindStringSubmatch(other.Title)
	return len(teams) == 2 && x != nil && y != nil && (x[1] == y[1] && x[2] == y[2] || x[1] == y[2] && x[2] == y[1])
}

func mergeOfficial(list []Story) []Story {
	var out []Story
	used := map[string]bool{}
	for _, v := range list {
		if !cnArticle.MatchString(v.Link) {
			continue
		}
		for _, alt := range list {
			if !official.MatchString(alt.Link) || !sameEdition(v, alt) {
				continue
			}
			v.Alternative = alt.Link
			if v.Image == "" {
				v.Image = alt.Image
			}
			v.Tags = alt.Tags
			used[alt.Link] = true
			break
		}
		out = append(out, v)
	}
	for _, v := range list {
		if !used[v.Link] && official.MatchString(v.Link) {
			out = append(out, v)
		}
	}
	return out
}
