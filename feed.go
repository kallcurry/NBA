package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"
)

var beijing = time.FixedZone("CST", 8*3600)

type Leader struct {
	PersonID                                        int
	Name, Points, Rebounds, Assists, Blocks, Steals string
}
type Team struct {
	TeamID        int
	Score         int
	Periods       []struct{ Score int }
	MarqueePlayer string
	TeamLeader    *Leader
}
type Game struct {
	ProviderID                string
	Source                    string
	HupuID                    string
	GameBreakStatus           string
	ObservedAt                int64
	GameID                    string
	GameTimeUTC               time.Time
	GameStatus                int
	GameStatusText, GameClock string
	Period                    int
	AwayTeam, HomeTeam        Team
}
type snapshot struct {
	Games []Game
	At    time.Time
}
type Board struct {
	snapshot
	Date  string
	Stale bool
}
type feed struct {
	sources *sources
	shared  *sharedScores
	db      *sql.DB
	mu      sync.Mutex
	locks   sync.Map
	dir     string
	fetch   func(string) ([]Game, error)
	cache   map[string]snapshot
}

var gameID = regexp.MustCompile("^\\d{10}$")

func parsePage(page []byte, date string) ([]Game, error) {
	_, s, ok := bytes.Cut(page, []byte(`id="__NEXT_DATA__"`))
	if !ok {
		return nil, errors.New("missing NBA page data")
	}
	_, s, _ = bytes.Cut(s, []byte(">"))
	s, _, _ = bytes.Cut(s, []byte("</script>"))
	var doc struct {
		Props struct {
			PageProps struct {
				SelectedDate string
				GameCardFeed struct {
					Modules []struct{ Cards []struct{ CardData Game } }
				}
				AllGamesInCurrentYear map[string]map[string]int
			}
		}
	}
	if err := json.Unmarshal(s, &doc); err != nil {
		return nil, err
	}
	p := doc.Props.PageProps
	if p.SelectedDate != date {
		return nil, errors.New("wrong NBA date")
	}
	games := []Game{}
	for _, m := range p.GameCardFeed.Modules {
		for _, c := range m.Cards {
			g := c.CardData
			if g.GameID == "" {
				continue
			}
			for _, t := range []Team{g.HomeTeam, g.AwayTeam} {
				if t.TeamID < 1610612737 || t.TeamID > 1610612766 {
					return nil, errors.New("invalid team")
				}
			}
			if !gameID.MatchString(g.GameID) || g.GameTimeUTC.IsZero() || g.GameStatus < 1 || g.GameStatus > 3 {
				return nil, errors.New("invalid status")
			}
			games = append(games, g)
		}
	}
	if len(games) == 0 {
		if n, ok := p.AllGamesInCurrentYear[date[:4]][date]; !ok || n != 0 {
			return nil, errors.New("unconfirmed empty schedule")
		}
	}
	return games, nil
}

var nbaClient = &http.Client{Timeout: 10 * time.Second}

func fetchDay(d string) ([]Game, error) {
	return fetchWithFallback(d, requestDay)
}
func fetchWithFallback(d string, get func(string, string) ([]Game, error)) ([]Game, error) {
	const base = "https://www.nba.com/games"
	games, err := get(base+"?date="+d, d)
	if err == nil {
		return games, nil
	}
	if d == time.Now().In(eastern).Format(time.DateOnly) {
		if fallback, e := get(base, d); e == nil {
			return fallback, nil
		}
	}
	return nil, err
}
func requestDay(url, d string) ([]Game, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Cache-Control", "no-cache")
	res, err := scoreClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("NBA HTTP %d", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 12<<20))
	if err != nil {
		return nil, err
	}
	return parsePage(raw, d)
}
func (f *feed) previous(date string) (snapshot, bool) {
	f.mu.Lock()
	prev, ok := f.cache[date]
	f.mu.Unlock()
	if !ok && f.dir != "" {
		var b []byte
		if f.db != nil {
			_ = f.db.QueryRow("SELECT payload FROM scores WHERE day=?", date).Scan(&b)
		}
		if len(b) == 0 {
			b, _ = os.ReadFile(filepath.Join(f.dir, date+".json"))
		}
		if len(b) > 0 && json.Unmarshal(b, &prev) != nil {
			return snapshot{}, false
		}
	}
	return prev, ok
}
func (f *feed) day(date string) (snapshot, bool) {
	// Adjacent Beijing days share an upstream request.
	lock, _ := f.locks.LoadOrStore(date, new(sync.Mutex))
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()
	prev, ok := f.previous(date)
	ttl := dayTTL(date, prev.Games, time.Now())
	if age := time.Since(prev.At); ok && age >= 0 && age < ttl {
		return prev, true
	}
	if v, hit := f.shared.get(date); hit && v.At.After(prev.At) {
		f.save(date, v)
		return v, true
	}
	games, err := f.fetch(date)
	if err != nil {
		fmt.Fprintln(os.Stderr, date, err)
		return prev, false
	}
	observed := time.Now().UnixMilli()
	for i := range games {
		games[i].ObservedAt = observed
	}
	for _, old := range prev.Games {
		for i, g := range games {
			if g.GameID == old.GameID && (g.GameStatus < old.GameStatus || g.GameStatus == 2 && old.GameStatus == 2 && g.Period < old.Period) {
				games[i] = old
			}
		}
	}
	next := snapshot{games, time.Now().UTC()}
	f.save(date, next)
	f.shared.put(date, next)
	return next, true
}
func (f *feed) save(date string, next snapshot) {
	path := filepath.Join(f.dir, date+".json")
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cache[date] = next
	if f.dir != "" {
		if b, e := json.Marshal(next); e == nil {
			if f.db != nil {
				_, e = f.db.Exec("INSERT OR REPLACE INTO scores(day,payload) VALUES(?,?)", date, b)
			}
			if (f.db == nil || e != nil) && os.WriteFile(path+".tmp", b, 0600) == nil {
				os.Rename(path+".tmp", path)
			}
		}
	}
}

// A Beijing day spans two NBA calendar dates. Filter by UTC tip-off after merging.
func mergeDays(day time.Time, read func(string) (snapshot, bool)) Board {
	type result struct {
		s  snapshot
		ok bool
	}
	ch := make(chan result, 2)
	for _, d := range []time.Time{day.AddDate(0, 0, -1), day} {
		go func() { s, ok := read(d.Format(time.DateOnly)); ch <- result{s, ok} }()
	}
	b := Board{Date: day.Format(time.DateOnly), snapshot: snapshot{Games: []Game{}}}
	seen := map[string]Game{}
	for range 2 {
		r := <-ch
		if !r.ok {
			b.Stale = true
		}
		if !r.s.At.IsZero() && (b.At.IsZero() || r.s.At.Before(b.At)) {
			b.At = r.s.At
		}
		for _, g := range r.s.Games {
			if g.GameTimeUTC.In(beijing).Format(time.DateOnly) == b.Date && g.GameStatus > seen[g.GameID].GameStatus {
				seen[g.GameID] = g
			}
		}
	}
	for _, g := range seen {
		b.Games = append(b.Games, g)
	}
	sort.Slice(b.Games, func(i, j int) bool {
		a, c := b.Games[i], b.Games[j]
		if a.GameTimeUTC.Equal(c.GameTimeUTC) {
			return a.GameID < c.GameID
		}
		return a.GameTimeUTC.Before(c.GameTimeUTC)
	})
	return b
}
