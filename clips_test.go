package main

import (
	"os"
	"strings"
	"testing"
)

func TestDomesticVideo(t *testing.T) {
	raw := []byte(`{"data":{"totalList":[{"vid":"w410399hddi","title":"赛后","duration":"00:03:46","type":"video","isPay":"0","cateDesc":"集锦","checkUpTime":"2026-12-31 10:49:24"}]}}`)
	items := gameClips(raw)
	if len(items) != 1 || items[0].Date != "2026-12-31T02:49:24Z" || videoURL(items[0].Link) != "" {
		t.Fatal(items)
	}
	for _, bad := range []string{strings.Replace(string(raw), `"0"`, `"1"`, 1), strings.Replace(string(raw), "w410399hddi", "?redirect=x", 1)} {
		if len(gameClips([]byte(bad))) != 0 {
			t.Fatal(bad)
		}
	}
	for _, bad := range []string{"https://china.nba.cn/videos?redirect=evil", "https://v.qq.com/x/page/12345678901.html?foo", "https://v.qq.com.evil/x/page/12345678901.html"} {
		if videoURL(bad) != "" {
			t.Fatal(bad)
		}
	}
	if videoURL("https://china.nba.cn/videos") != "" {
		t.Fatal("channel is not a video")
	}
	s := sources{get: func(url string) ([]byte, error) {
		if strings.HasSuffix(url, ".htm") && strings.Contains(url, "/record/") {
			return []byte(`{"date":"2026-12-29","list":[{"type":"basketball","title":"今日十佳球","jijin_url":"/nba/2026/1229-1229a6ce710.htm"}]}`), nil
		}
		return []byte(`2026-12-29 21:51:40 <a href="https://v.qq.com/x/cover/mzc00200ua7rlp0/j4103bttfv8.html" target="_blank"> [今日十佳球-腾讯]`), nil
	}}
	if v := s.topClips("2026-12-29"); len(v) != 1 || v[0].Link != qqClip("j4103bttfv8") {
		t.Fatal(v)
	}
}
func TestRealClips(t *testing.T) {
	if os.Getenv("COURTSIDE_LIVE_MEDIA") != "1" {
		t.Skip()
	}
	m, e := fetchMagazine()
	if e != nil {
		t.Fatal(e)
	}
	counts := map[string]int{}
	for _, v := range m.Items {
		counts[v.Source+v.Kind]++
	}
	t.Log(counts)
}

func TestOfficialCatalog(t *testing.T) {
	records := parseCards([]byte(`[
 {"Title":"31日十佳球","Link":"https://china.nba.cn/article/2612311312259901","Image":"https://invalid.example/photo"},
 {"Title":"重复","Link":"https://china.nba.cn/article/2612311312259901"},
 {"Title":"【全场集锦】爵士111-115尼克斯","Duration":"04:05","Link":"https://china.nba.cn/article/2612311318217401"},
 {"Title":"马尔卡宁vs尼克斯 24分8篮板","Duration":"03:11","Link":"https://china.nba.cn/article/2612311312259902"},
 {"Title":"bad","Link":"https://china.nba.cn/article/2612311312259901?foo"}
 ]`))
	if len(records) != 3 || records[0].Image != "" || records[0].PlayDate != "2026-12-30" {
		t.Fatalf("bad index: %+v", records)
	}
	us := Story{Title: "Top 10 Plays - December 30, 2026", Kind: "十佳球", Link: "https://www.nba.com/watch/video/top-10-plays-december-30-2026", PlayDate: "2026-12-30", Tags: []string{"First Last"}}
	merged := mergeOfficial(append(records, us))
	if len(merged) != 3 || merged[0].Alternative != us.Link || len(merged[0].Tags) != 1 {
		t.Fatal(merged)
	}
	us.PlayDate = "2026-12-29"
	if sameEdition(records[0], us) {
		t.Fatal("different top plays edition")
	}
	for _, tc := range []struct {
		i     int
		title string
		match bool
	}{
		{1, "尼克斯115-111爵士", true}, {1, "尼克斯115-113爵士", false}, {1, "尼克斯115-111公牛", false},
		{2, "马尔卡宁24分5记三分 爵士111-115尼克斯", true}, {2, "马尔卡宁25分 爵士111-115尼克斯", false}, {2, "乔治24分 爵士111-115尼克斯", false},
	} {
		cn := records[tc.i]
		other := Story{Title: tc.title, Kind: cn.Kind, Date: cn.Date}
		if sameEdition(cn, other) != tc.match {
			t.Error(tc.title)
		}
		other.Date = "2026-12-20T04:30:00Z"
		if sameEdition(cn, other) {
			t.Error("different day")
		}
	}
}
