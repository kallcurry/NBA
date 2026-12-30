package main

import "testing"

func TestMagazine(t *testing.T) {
	m, err := parseMagazine([]byte(`<script id="__NEXT_DATA__">{"props":{"pageProps":{"home":{"headlines":{"items":[{"title":"Trade","permalink":"https://www.nba.com/news/trade"},{"title":"Outside","permalink":"https://nba.com.example/news/a"}]},"mainFeed":[{"value":{"content":[{"title":"Plays","permalink":"https://www.nba.com/watch/video/top-10-today?collection=a"},{"title":"Duplicate","permalink":"https://www.nba.com/watch/video/top-10-today"}]}}]}}}}</script>`))
	if err != nil || len(m.Items) != 2 || m.Items[0].Kind != "十佳球" || m.Items[1].Kind != "资讯" {
		t.Fatal(m, err)
	}
	if new(App).OpenStory("https://www.nba.com.evil.test/news/a") == nil {
		t.Fatal("external host")
	}
}

func TestTopEdition(t *testing.T) {
	var items []Story
	addArticle(&items, []byte(`{"title":"Top 10 Plays - December 29, 2026","date":"2026-12-30T07:05:55Z","permalink":"https://www.nba.com/watch/video/top-10-plays-december-29-2026","taxonomy":{"tags":{"guard":"Sam Guard"}}}`))
	if len(items) != 1 || items[0].PlayDate != "2026-12-29" || len(items[0].Tags) != 1 {
		t.Fatal(items)
	}
}
