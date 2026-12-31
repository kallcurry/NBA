package main

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// Keep a single identity for open tabs even if Hupu is the only source at startup.
type sources struct {
	get      func(string) ([]byte, error)
	games    sync.Map
	tips     sync.Map
	cooldown sync.Map
}

func (s *sources) allowed(key string) bool {
	v, ok := s.cooldown.Load(key)
	return !ok || time.Since(v.(time.Time)) > 30*time.Second
}
func (s *sources) hp(date string) ([]Game, error) {
	v, ok := s.tips.Load(date)
	if !ok {
		raw, e := s.get(hpBase + "/schedule/" + date)
		if e != nil {
			return nil, e
		}
		v = hpTimes(string(raw))
		if len(v.(map[string]string)) == 0 {
			return nil, unavailable
		}
		s.tips.Store(date, v)
	}
	raw, e := s.get(hpBase + "/games/" + date)
	if e != nil {
		return nil, e
	}
	return hpSchedule(raw, date, v.(map[string]string))
}
func (s *sources) qq(date string) ([]Game, error) {
	raw, e := s.get(qqBase + "/matchUnion/list?columnId=100000&startTime=" + date + "&endTime=" + date)
	if e != nil {
		return nil, e
	}
	return qqSchedule(raw, date)
}
func pair(g, h Game) bool {
	return g.AwayTeam.TeamID == h.AwayTeam.TeamID && g.HomeTeam.TeamID == h.HomeTeam.TeamID && g.GameTimeUTC.In(beijing).Format(time.DateOnly) == h.GameTimeUTC.In(beijing).Format(time.DateOnly)
}
func behind(g, h Game) bool {
	return g.GameStatus < h.GameStatus || g.GameStatus == 2 && h.GameStatus == 2 && (g.Period < h.Period || g.Period == h.Period && (g.AwayTeam.Score+g.HomeTeam.Score < h.AwayTeam.Score+h.HomeTeam.Score || g.GameClock != "" && h.GameClock != "" && secondsLeft(g.GameClock) > secondsLeft(h.GameClock)+2))
}
func secondsLeft(v string) int {
	if m := clockCode.FindStringSubmatch(v); m != nil {
		return count(m[1])*60 + count(strings.Split(m[2], ".")[0])
	}
	m, s, _ := strings.Cut(v, ":")
	return count(m)*60 + count(strings.Split(s, ".")[0])
}
func compatible(b Board, prev snapshot) bool {
	if b.Stale {
		return false
	}
	seen := make(map[string]bool)
	for _, g := range b.Games {
		if seen[g.GameID] || g.GameStatus == 3 && g.AwayTeam.Score == 0 && g.HomeTeam.Score == 0 {
			return false
		}
		seen[g.GameID] = true
	}
	for _, old := range prev.Games {
		if old.GameStatus == 1 && (len(b.Games) == 0 || b.Games[0].Source == "") {
			continue
		}
		found := false
		for _, g := range b.Games {
			if pair(g, old) {
				if (old.Source != g.Source || g.Source != "") && behind(g, old) {
					return false
				}
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
func (f *feed) board(day time.Time) Board {
	s := f.sources
	if s == nil {
		return mergeDays(day, f.day)
	}
	date := day.Format(time.DateOnly)
	key := date + "-view"
	lock, _ := f.locks.LoadOrStore(key, new(sync.Mutex))
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()
	prev, hot := f.previous(key)
	if hot && time.Since(prev.At) < dayTTL(date, prev.Games, time.Now()) {
		return Board{snapshot: prev, Date: date}
	}
	ch := make(chan Board, 3)
	run := func(k string, fn func() Board) {
		go func() {
			b := fn()
			if b.Stale {
				s.cooldown.Store(k, time.Now())
			}
			ch <- b
		}()
	}
	n := 0
	var last Board
	if s.allowed(key + "nba") {
		n++
		run(key+"nba", func() Board { return mergeDays(day, f.day) })
	}
	domestic, slow := false, false
	timer := time.NewTimer(1700 * time.Millisecond)
	defer timer.Stop()
	for {
		if n == 0 || slow {
			slow = false
			if domestic {
				break
			}
			domestic = true
			for k, fn := range map[string]func(string) ([]Game, error){"qq": s.qq, "hp": s.hp} {
				if !s.allowed(key + k) {
					continue
				}
				n++
				run(key+k, func() Board {
					v, e := fn(date)
					now := time.Now().UTC()
					for i := range v {
						v[i].ObservedAt = now.UnixMilli()
					}
					return Board{Date: date, Stale: e != nil, snapshot: snapshot{v, now}}
				})
			}
			if n == 0 {
				break
			}
		}
		select {
		case <-timer.C:
			if !domestic {
				slow = true
			}
		case b := <-ch:
			n--
			if !compatible(b, prev) {
				if b.Stale && len(b.Games) > 0 {
					last = b
				}
				continue
			}
			games := append([]Game{}, b.Games...)
			for i := range games {
				g := &games[i]
				if g.Source != "虎扑" {
					g.ProviderID = g.GameID
				}
				for _, old := range prev.Games {
					if pair(*g, old) {
						if g.HupuID == "" {
							g.HupuID = old.HupuID
						}
						if g.ProviderID == "" {
							g.ProviderID = old.ProviderID
						}
						if strings.HasPrefix(old.GameID, "9") || g.Source == "虎扑" {
							g.GameID = old.GameID
						}
						break
					}
				}
				s.games.Store(g.GameID, *g)
			}
			sort.SliceStable(games, func(i, j int) bool { return games[i].GameTimeUTC.Before(games[j].GameTimeUTC) })
			b.Games = games
			b.At = time.Now().UTC()
			f.save(key, b.snapshot)
			return b
		}
	}
	if len(prev.Games) > 0 || last.Date == "" {
		last = Board{snapshot: prev, Date: date, Stale: true}
	}
	if last.Games == nil {
		last.Games = []Game{}
	}
	for _, g := range last.Games {
		s.games.Store(g.GameID, g)
	}
	return last
}
func matchStats(r Recap, g Game) bool {
	return r.Away.TeamID == g.AwayTeam.TeamID && r.Home.TeamID == g.HomeTeam.TeamID && r.Away.Score == g.AwayTeam.Score && r.Home.Score == g.HomeTeam.Score && len(r.Away.Players) > 0 && len(r.Home.Players) > 0 && r.Away.Statistics != nil && r.Home.Statistics != nil
}
func (a *App) getStats(slug, id string) (Recap, error) {
	s := a.scores.sources
	var g Game
	if s != nil {
		if v, ok := s.games.Load(id); ok {
			g = v.(Game)
		}
	}
	if g.ProviderID != "" && gameID.MatchString(g.ProviderID) {
		id = g.ProviderID
		slug = slug[:len(slug)-10] + id
	}
	primary := func() (Recap, error) {
		r, e := requestRecap(slug, id, "play-by-play")
		if e != nil {
			r, e = requestRecap(slug, id, "box-score")
		}
		return r, e
	}
	if g.GameID == "" {
		return primary()
	}
	ch := make(chan Recap, 3)
	n := 0
	start := func(k string, fetch func() (Recap, error)) {
		if !s.allowed(k) {
			return
		}
		n++
		go func() {
			r, e := fetch()
			if e != nil {
				s.cooldown.Store(k, time.Now())
				r = Recap{}
			}
			ch <- r
		}()
	}
	if !strings.HasPrefix(id, "9") && g.Source == "" {
		start("stats-nba-"+id, primary)
	}
	timer := time.NewTimer(1400 * time.Millisecond)
	defer timer.Stop()
	var partial Recap
	if n > 0 {
		select {
		case r := <-ch:
			n--
			if matchStats(r, g) {
				return r, nil
			}
			partial = r
		case <-timer.C:
		}
	}
	start("stats-qq-"+id, func() (Recap, error) {
		qid := id
		if strings.HasPrefix(qid, "9") {
			list, e := s.qq(g.GameTimeUTC.In(beijing).Format(time.DateOnly))
			if e != nil {
				return Recap{}, e
			}
			qid = ""
			for _, v := range list {
				if pair(v, g) {
					qid = v.GameID
					break
				}
			}
			if qid == "" {
				return Recap{}, unavailable
			}
		}
		raw, e := s.get(qqBase + "/kbs/matchStat?mid=100000:1" + qid)
		if e != nil {
			return Recap{}, e
		}
		return qqDetail(raw, g)
	})
	start("stats-hp-"+id, func() (Recap, error) {
		h := g
		if h.HupuID == "" {
			list, e := s.hp(g.GameTimeUTC.In(beijing).Format(time.DateOnly))
			if e != nil {
				return Recap{}, e
			}
			for _, v := range list {
				if pair(v, g) {
					h.HupuID = v.HupuID
					break
				}
			}
		}
		if h.HupuID == "" {
			return Recap{}, unavailable
		}
		raw, e := s.get(hpBase + "/games/boxscore/" + h.HupuID)
		if e != nil {
			return Recap{}, e
		}
		return hpDetail(raw, h)
	})
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	for ; n > 0; n-- {
		var r Recap
		select {
		case r = <-ch:
		case <-deadline.C:
			n = 0
			continue
		}
		if matchStats(r, g) {
			fillMissing(&r, partial)
			return r, nil
		}
		if r.Away.TeamID == g.AwayTeam.TeamID && r.Home.TeamID == g.HomeTeam.TeamID && (partial.Away.TeamID == 0 || r.Away.Score+r.Home.Score > partial.Away.Score+partial.Home.Score) {
			partial = r
		}
	}
	if partial.Away.TeamID != 0 {
		return partial, nil
	}
	if g.Source != "" && !strings.HasPrefix(id, "9") {
		return primary()
	}
	return Recap{}, unavailable
}
