package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"log"
	"net"
	"net/http"
	"os"
	"time"
	_ "time/tzdata"
)

var eastern, _ = time.LoadLocation("America/New_York")
var scoreClient = &http.Client{Timeout: 4500 * time.Millisecond}

const liveInterval = 2500 * time.Millisecond

func fast(games []Game, now time.Time) bool {
	for _, g := range games {
		if g.GameStatus == 2 {
			return true
		}
		until := g.GameTimeUTC.Sub(now)
		if g.GameStatus == 1 && until <= 2*time.Minute && until >= -90*time.Minute {
			return true
		}
	}
	return false
}
func dayTTL(date string, games []Game, now time.Time) time.Duration {
	if fast(games, now) {
		return 1900 * time.Millisecond
	}
	if date < now.UTC().Add(-48*time.Hour).Format(time.DateOnly) || date > now.UTC().Format(time.DateOnly) {
		return 5 * time.Minute
	}
	return 9 * time.Second
}

// Shared hot cache is opt-in. A standalone desktop needs only SQLite.
type sharedScores struct{ client *redis.Client }

func openShared() *sharedScores {
	addr := os.Getenv("COURTSIDE_REDIS_URL")
	if addr == "" {
		return nil
	}
	opt, err := redis.ParseURL(addr)
	if err != nil {
		log.Print("Invalid Redis URL; using local cache")
		return nil
	}
	opt.MaxRetries = -1
	opt.DialTimeout = 180 * time.Millisecond
	opt.ReadTimeout = 180 * time.Millisecond
	opt.WriteTimeout = 180 * time.Millisecond
	opt.ContextTimeoutEnabled = true
	return &sharedScores{redis.NewClient(opt)}
}
func (s *sharedScores) get(date string) (snapshot, bool) {
	var v snapshot
	if s == nil {
		return v, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 220*time.Millisecond)
	defer cancel()
	b, err := s.client.Get(ctx, "courtside:v1:"+date).Bytes()
	if err != nil || json.Unmarshal(b, &v) != nil || v.Games == nil {
		return snapshot{}, false
	}
	for _, g := range v.Games {
		if !gameID.MatchString(g.GameID) || g.GameTimeUTC.IsZero() || g.GameStatus < 1 || g.GameStatus > 3 || g.AwayTeam.TeamID < 1610612737 || g.AwayTeam.TeamID > 1610612766 || g.HomeTeam.TeamID < 1610612737 || g.HomeTeam.TeamID > 1610612766 {
			return snapshot{}, false
		}
	}
	age := time.Since(v.At)
	return v, age >= 0 && age < dayTTL(date, v.Games, time.Now())
}
func (s *sharedScores) put(date string, v snapshot) {
	if s == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 220*time.Millisecond)
	defer cancel()
	if b, e := json.Marshal(v); e == nil {
		_ = s.client.Set(ctx, "courtside:v1:"+date, b, dayTTL(date, v.Games, time.Now())).Err()
	}
}

func (a *App) CachedToday() Board {
	today := time.Now().In(beijing).Format(time.DateOnly)
	if v, _ := a.scores.previous(today + "-view"); len(v.Games) > 0 {
		for _, g := range v.Games {
			if a.scores.sources != nil {
				a.scores.sources.games.Store(g.GameID, g)
			}
		}
		return Board{snapshot: v, Date: today, Stale: true}
	}
	return mergeDays(time.Now().In(beijing), func(d string) (snapshot, bool) { v, _ := a.scores.previous(d); return v, false })
}
func (a *App) LiveURL() string { return a.liveURL }

// Only this process receives the random path. The listener never binds to LAN.
func (a *App) startStream() func() {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		log.Print("Using polling: ", err)
		return func() {}
	}
	path := "/" + rand.Text()
	a.liveURL = "ws://" + l.Addr().String() + path
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+path, a.stream)
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 4 * time.Second}
	go server.Serve(l)
	return func() { _ = server.Close() }
}
func (a *App) stream(w http.ResponseWriter, r *http.Request) {
	up := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		switch origin {
		case "null":
			return a.liveURL != ""
		case "wails://wails.localhost", "http://wails.localhost", "https://wails.localhost", "wails://wails", "http://127.0.0.1:45327", "":
			return true
		}
		return false
	}}
	conn, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.SetReadLimit(128)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
	var last []byte
	var sent time.Time
	var confirmClock bool
	for {
		start := time.Now()
		board := a.scores.board(start.In(beijing))
		pause := 10 * time.Second
		if fast(board.Games, start) {
			pause = liveInterval
		}
		// No animation or rerender for an unchanged scoreboard. Send heartbeats.
		games := append([]Game(nil), board.Games...)
		for i := range games {
			games[i].ObservedAt = 0
		}
		signature, _ := json.Marshal([]any{board.Date, board.Stale, games})
		changed := !bytes.Equal(signature, last)
		// One confirming frame cancels a local clock estimate when play stops.
		if changed || confirmClock || time.Since(sent) >= 9*time.Second {
			confirmClock = changed && pause == liveInterval
			conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
			if conn.WriteJSON(board) != nil {
				return
			}
			sent = time.Now()
			last = signature
		}
		select {
		case <-done:
			return
		case <-time.After(max(250*time.Millisecond, pause-time.Since(start))):
		}
	}
}
