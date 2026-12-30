package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const payload = `<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"selectedDate":"2026-12-29","gameCardFeed":{"modules":[{"cards":[{"cardData":{"gameId":"0022600462","gameStatus":2,"period":4,"gameClock":"PT01M20.00S","gameTimeUtc":"2026-12-30T00:00:00Z","awayTeam":{"teamId":1610612741,"score":98},"homeTeam":{"teamId":1610612737,"score":100}}}]}]}}}}</script>`

func TestParse(t *testing.T) {
	games, err := parsePage([]byte(payload), "2026-12-29")
	if err != nil || len(games) != 1 || games[0].AwayTeam.Score != 98 {
		t.Fatal(games, err)
	}
	if _, err = parsePage([]byte(payload), "2026-12-30"); err == nil {
		t.Fatal("wrong day accepted")
	}
	if _, err = parsePage([]byte("Access denied"), "2026-12-29"); err == nil {
		t.Fatal("error page accepted")
	}
}
func TestLiveRecovery(t *testing.T) {
	var round int
	f := feed{dir: t.TempDir(), cache: map[string]snapshot{}, fetch: func(date string) ([]Game, error) {
		if round == 2 {
			return nil, errors.New("offline")
		}
		g, _ := parsePage([]byte(payload), "2026-12-29")
		g[0].AwayTeam.Score += round
		if round == 3 {
			g[0].GameStatus = 3
		}
		g = append(g, Game{GameID: "0022600463", GameStatus: 1, GameTimeUTC: g[0].GameTimeUTC.Add(16 * time.Hour)})
		return g, nil
	}}
	day, _ := time.ParseInLocation(time.DateOnly, "2026-12-30", beijing)
	for i, score := range []int{98, 99, 99, 101, 101} {
		round = i
		f.cache = map[string]snapshot{}
		b := f.board(day)
		if b.Stale != (i == 2) || len(b.Games) != 1 || b.Games[0].AwayTeam.Score != score {
			t.Fatal(i, b)
		}
	}
}
func TestSingleFlight(t *testing.T) {
	var calls atomic.Int32
	f := feed{cache: map[string]snapshot{}, fetch: func(d string) ([]Game, error) { calls.Add(1); return nil, nil }}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() { defer wg.Done(); f.day("2026-12-30") }()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal(fmt.Sprint(calls.Load()))
	}
}
