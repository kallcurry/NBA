package main

import (
	"encoding/json"
	"html"
	"regexp"
	"sort"
	"strings"
	"time"
)

func qqClip(id string) string { return "https://v.qq.com/x/page/" + id + ".html" }

func gameClips(raw []byte) []Story {
	var index struct {
		Code int
		Data struct {
			TotalList []struct{ Type, IsPay, Vid, Title, CateDesc, CheckUpTime, Pic, Duration string }
		}
	}
	if json.Unmarshal(raw, &index) != nil || index.Code != 0 {
		return nil
	}
	var result []Story
	stars := 0
	for _, v := range index.Data.TotalList {
		link := qqClip(v.Vid)
		t, e := time.ParseInLocation(time.DateTime, v.CheckUpTime, beijing)
		length, err := time.Parse(time.TimeOnly, v.Duration)
		if e != nil || err != nil || v.Type != "video" || v.IsPay != "0" || v.Title == "" || !qqVideo.MatchString(link) {
			continue
		}
		kind := "高光"
		switch {
		case strings.Contains(v.Title, "十佳球"):
			kind = "十佳球"
		case v.CateDesc == "集锦" && length.Minute() >= 2:
			kind = "集锦"
		case v.CateDesc == "球星" && stars < 2:
			stars++
		default:
			continue
		}
		if !strings.HasPrefix(v.Pic, "https://vpic-cover.puui.qpic.cn/") {
			v.Pic = ""
		}
		result = append(result, Story{Title: html.UnescapeString(v.Title), Date: t.UTC().Format(time.RFC3339), Kind: kind, Image: v.Pic, Link: link, Duration: strings.TrimPrefix(v.Duration, "00:"), Source: "腾讯体育"})
	}
	return result
}

var topPath = regexp.MustCompile(`^/nba/[0-9]{4}/[0-9]{4}-[a-zA-Z0-9]+\.htm$`)
var topVideo = regexp.MustCompile(`href="https://v\.qq\.com/x/(?:cover/[a-zA-Z0-9]+|page)/([a-zA-Z0-9]{11})\.html"[^>]*>\s*\[今日十佳球-腾讯\]`)
var topImage = regexp.MustCompile(`src="//(tu\.duoduocdn\.com/v/img/[0-9]+/[0-9_]+\.jpg)"`)
var published = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}`)

// Only use an explicitly published Tencent player. Social post links aren't players.
func (s *sources) topClips(day string) []Story {
	raw, err := s.get("https://s.qiumibao.com/json/record/" + day + ".htm")
	var records struct {
		Date string
		List []struct {
			Title, Type string
			Path        string `json:"jijin_url"`
		}
	}
	if err != nil || json.Unmarshal(raw, &records) != nil || records.Date != day {
		return nil
	}
	for _, row := range records.List {
		if row.Type != "basketball" || !strings.HasPrefix(row.Title, "今日十佳球") || !topPath.MatchString(row.Path) {
			continue
		}
		page, err := s.get("https://www.zhibo8.com" + row.Path)
		if err != nil {
			return nil
		}
		m := topVideo.FindSubmatch(page)
		t, e := time.ParseInLocation(time.DateTime, string(published.Find(page)), beijing)
		if m == nil || e != nil || t.Format(time.DateOnly) != day {
			return nil
		}
		v := Story{Title: row.Title, Kind: "十佳球", Source: "直播吧 · 腾讯视频", Link: qqClip(string(m[1])), Date: t.UTC().Format(time.RFC3339)}
		if pic := topImage.FindSubmatch(page); pic != nil {
			v.Image = "https://" + string(pic[1])
		}
		return []Story{v}
	}
	return nil
}

func (s *sources) dailyClips(day string) []Story {
	games, _ := s.qq(day)
	var out []Story
	ch := make(chan []Story, len(games))
	n := 0
	for _, g := range games {
		if g.GameStatus < 2 {
			continue
		}
		n++
		go func(id string) {
			raw, _ := s.get(qqBase + "/kbs/matchVideo?mid=100000:1" + id)
			ch <- gameClips(raw)
		}(g.GameID)
		if n == 6 {
			break
		}
	}
	for i := 0; i < n; i++ {
		out = append(out, (<-ch)...)
	}
	return out
}

// A slow or unavailable provider must not block the other feeds.
func fetchMagazine() (Magazine, error) {
	now := time.Now().In(beijing)
	s := sources{get: publicData}
	ch := make(chan []Story, 5)
	go func() { v, _ := nbaMagazine(); ch <- v.Items }()
	go func() {
		list := s.dailyClips(now.Format(time.DateOnly))
		if len(list) == 0 {
			list = s.dailyClips(now.AddDate(0, 0, -1).Format(time.DateOnly))
		}
		ch <- list
	}()
	for i := 0; i < 3; i++ {
		go func(day string) { ch <- s.topClips(day) }(now.AddDate(0, 0, -i).Format(time.DateOnly))
	}
	timer := time.NewTimer(9 * time.Second)
	defer timer.Stop()
	seen := map[string]bool{}
	v := Magazine{At: now.UTC()}
collect:
	for i := 0; i < 5; i++ {
		select {
		case list := <-ch:
			for _, item := range list {
				if !seen[item.Link] {
					seen[item.Link] = true
					v.Items = append(v.Items, item)
				}
			}
		case <-timer.C:
			break collect
		}
	}
	if len(v.Items) == 0 {
		return Magazine{}, unavailable
	}
	sort.SliceStable(v.Items, func(i, j int) bool { return v.Items[i].Date > v.Items[j].Date })
	return v, nil
}
