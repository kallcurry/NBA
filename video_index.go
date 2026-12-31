package main

import (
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
	if cards := parseCards(raw); len(cards) > 0 {
		videoIndex.cards = cards
		videoIndex.at = time.Now()
	}
	return videoIndex.cards
}
