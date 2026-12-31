package main

import (
	"os"
	"strings"
	"testing"
)

func TestDomesticVideo(t *testing.T) {
	raw := []byte(`{"data":{"totalList":[{"vid":"w410399hddi","title":"赛后","duration":"00:03:46","type":"video","isPay":"0","cateDesc":"集锦","checkUpTime":"2026-12-31 10:49:24"}]}}`)
	items := gameClips(raw)
	if len(items) != 1 || items[0].Date != "2026-12-31T02:49:24Z" || videoURL(items[0].Link) != "https://v.qq.com/txp/iframe/player.html?vid=w410399hddi" {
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
	if videoURL("https://china.nba.cn/videos") == "" {
		t.Fatal("missing China entry")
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
