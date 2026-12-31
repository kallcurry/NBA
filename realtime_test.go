package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestRealtimeStream(t *testing.T) {
	var calls atomic.Int32
	now := time.Now().In(beijing)
	tip := time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, beijing)
	f := &feed{cache: map[string]snapshot{}, fetch: func(date string) ([]Game, error) {
		if date != tip.In(eastern).Format(time.DateOnly) {
			return []Game{}, nil
		}
		return []Game{{GameID: "0022600471", GameTimeUTC: tip, GameStatus: 2, Period: 1, AwayTeam: Team{Score: int(calls.Add(1))}}}, nil
	}}
	a := &App{scores: f}
	server := httptest.NewServer(http.HandlerFunc(a.stream))
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	if _, response, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": {"https://example.com"}}); err == nil || response == nil || response.StatusCode != 403 {
		t.Fatal("unexpected origin accepted")
	}
	ws, _, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": {"http://wails.localhost"}})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	ws.SetReadDeadline(time.Now().Add(7 * time.Second))
	for score := 1; score <= 2; score++ {
		var b Board
		if err := ws.ReadJSON(&b); err != nil {
			t.Fatal(err)
		}
		if b.Stale || len(b.Games) != 1 || b.Games[0].AwayTeam.Score != score || b.Games[0].ObservedAt == 0 {
			t.Fatalf("frame %+v", b)
		}
	}
	if b := a.CachedToday(); !b.Stale || len(b.Games) != 1 || calls.Load() != 2 {
		t.Fatalf("wrong startup cache %+v", b)
	}
}
func TestLiveBackup(t *testing.T) {
	d := time.Now().In(eastern).Format(time.DateOnly)
	get := func(url, date string) ([]Game, error) {
		if strings.Contains(url, "?") {
			return nil, errors.New("timeout")
		}
		if date != d {
			t.Fatal("used today's page for an unrelated day")
		}
		return []Game{{GameStatus: 2}}, nil
	}
	if v, e := fetchWithFallback(d, get); e != nil || !fast(v, time.Now()) {
		t.Fatal("missing fallback")
	}
	if _, e := fetchWithFallback("2020-01-01", get); e == nil {
		t.Fatal("wrong date")
	}
}
func TestSharedScores(t *testing.T) {
	addr := os.Getenv("COURTSIDE_TEST_REDIS_URL")
	if addr == "" {
		t.Skip("requires isolated Redis")
	}
	t.Setenv("COURTSIDE_REDIS_URL", addr)
	s := openShared()
	defer s.client.Close()
	date := time.Now().In(eastern).Format(time.DateOnly)
	s.put(date, snapshot{At: time.Now(), Games: []Game{{GameID: "0022600471", GameTimeUTC: time.Now(), GameStatus: 2, AwayTeam: Team{TeamID: 1610612737}, HomeTeam: Team{TeamID: 1610612738}}}})
	f := feed{shared: s, cache: map[string]snapshot{}, fetch: func(string) ([]Game, error) { t.Fatal("unexpected fetch"); return nil, nil }}
	if v, ok := f.day(date); !ok || len(v.Games) != 1 {
		t.Fatal("cache miss")
	}
	s.client.Close()
	if _, ok := s.get(date); ok {
		t.Fatal("closed Redis is not available")
	}
}
