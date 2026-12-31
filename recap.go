package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ScoreEvent struct {
	Period                                  int
	Clock, PlayerName, ScoreHome, ScoreAway string
}
type BoxStats struct{ FieldGoalsMade, FieldGoalsAttempted, ThreePointersMade, ThreePointersAttempted, FreeThrowsMade, FreeThrowsAttempted, ReboundsTotal, ReboundsOffensive, Assists, Steals, Blocks, Turnovers, FoulsPersonal int }
type GameSide struct {
	Players, Inactives []PlayerLine
	TeamID, Score      int
	Statistics         *BoxStats
}
type Recap struct {
	Stale      bool
	Source     string
	Splits     [][]int
	Clips      []Story
	Away, Home GameSide
	Events     []ScoreEvent
	At         time.Time
	Final      bool
}

var matchupID = regexp.MustCompile(`^[a-z]{3}-vs-[a-z]{3}-[0-9]{10}$`)
var clockCode = regexp.MustCompile(`^PT(\d{1,2})M(\d{1,2}(?:\.\d+)?)S$`)

func parseRecap(raw []byte, id string) (Recap, error) {
	_, s, ok := bytes.Cut(raw, []byte(`id="__NEXT_DATA__"`))
	if !ok {
		return Recap{}, errors.New("missing NBA game page")
	}
	_, s, _ = bytes.Cut(s, []byte(">"))
	s, _, _ = bytes.Cut(s, []byte("</script>"))
	var page struct {
		Props struct {
			PageProps struct {
				Game struct {
					GameRecap          json.RawMessage
					GameID             string
					GameStatus         int
					AwayTeam, HomeTeam GameSide
				}
				HighlightVideos json.RawMessage
				PlayByPlay      struct {
					GameID  string
					Actions []ScoreEvent
				}
			}
		}
	}
	if err := json.Unmarshal(s, &page); err != nil {
		return Recap{}, err
	}
	g, p := page.Props.PageProps.Game, page.Props.PageProps.PlayByPlay
	if g.GameID != id || g.GameStatus < 2 {
		return Recap{}, errors.New("wrong game")
	}
	for _, team := range []GameSide{g.AwayTeam, g.HomeTeam} {
		for _, p := range team.Players {
			if p.Statistics == nil {
				continue
			}
			stats := p.Statistics
			switch string(p.Played) {
			case "0", `"0"`, "false":
				stats.Minutes = ""
				continue
			}
			if m := clockCode.FindStringSubmatch(stats.Minutes); m != nil {
				minutes, _ := strconv.Atoi(m[1])
				sec, _ := strconv.ParseFloat(m[2], 64)
				stats.Minutes = fmt.Sprintf("%02d:%02d", minutes, int(sec))
			}
		}
	}
	r := Recap{Away: g.AwayTeam, Home: g.HomeTeam, At: time.Now().UTC(), Final: g.GameStatus == 3}
	addArticle(&r.Clips, g.GameRecap)
	var videos []json.RawMessage
	if json.Unmarshal(page.Props.PageProps.HighlightVideos, &videos) == nil {
		for _, raw := range videos {
			addArticle(&r.Clips, raw)
		}
	}
	if p.GameID != id {
		return r, nil
	}
	// Reject partial or corrected play feeds instead of inventing scoring runs.
	var events []ScoreEvent
	x, y, period, remaining := 0, 0, 0, 0.0
	for _, v := range p.Actions {
		if v.ScoreAway == "" || v.ScoreHome == "" {
			continue
		}
		a, ea := strconv.Atoi(v.ScoreAway)
		b, eb := strconv.Atoi(v.ScoreHome)
		if ea != nil || eb != nil || a < x || b < y || a-x+b-y > 3 || (a > x && b > y) {
			return r, nil
		}
		if a == x && b == y {
			continue
		}
		m := clockCode.FindStringSubmatch(v.Clock)
		if m == nil {
			return r, nil
		}
		min, _ := strconv.Atoi(m[1])
		sec, _ := strconv.ParseFloat(m[2], 64)
		left := float64(min*60) + sec
		if v.Period < 1 || v.Period < period || (v.Period == period && left > remaining) || left > 720 || (v.Period > 4 && left > 300) {
			return r, nil
		}
		x, y, period, remaining = a, b, v.Period, left
		events = append(events, v)
	}
	if x == r.Away.Score && y == r.Home.Score {
		r.Events = events
	}
	return r, nil
}

// Keep independent sections only for the same matchup and score snapshot.
func fillMissing(r *Recap, old Recap) {
	if r.Away.TeamID != old.Away.TeamID || r.Home.TeamID != old.Home.TeamID || r.Away.Score != old.Away.Score || r.Home.Score != old.Home.Score {
		return
	}
	links := map[string]bool{}
	for _, v := range r.Clips {
		links[v.Link] = true
	}
	for _, v := range old.Clips {
		if !links[v.Link] {
			r.Clips = append(r.Clips, v)
			links[v.Link] = true
		}
	}
	if len(r.Splits) == 0 {
		r.Splits = old.Splits
	}
	if len(r.Events) == 0 {
		r.Events = old.Events
	}
	fill := func(side *GameSide, prior GameSide) {
		if side.Statistics == nil {
			side.Statistics = prior.Statistics
		}
		if len(side.Players) == 0 {
			side.Players = prior.Players
		}
		if side.Inactives == nil && r.Source == old.Source {
			side.Inactives = prior.Inactives
		}
	}
	fill(&r.Away, old.Away)
	fill(&r.Home, old.Home)
}

var recapLocks [64]sync.Mutex

func (a *App) Recap(slug string) (Recap, error) {
	if !matchupID.MatchString(slug) {
		return Recap{}, errors.New("invalid matchup")
	}
	id := slug[len(slug)-10:]
	n, _ := strconv.Atoi(id[len(id)-4:])
	lock := &recapLocks[n%len(recapLocks)]
	lock.Lock()
	defer lock.Unlock()
	db := a.scores.db
	var cached Recap
	if db != nil {
		var buf []byte
		if db.QueryRow("SELECT payload FROM recaps WHERE id=?", id).Scan(&buf) == nil && json.Unmarshal(buf, &cached) == nil {
			ttl := 4500 * time.Millisecond
			if cached.Final && cached.Away.Statistics != nil && cached.Home.Statistics != nil && len(cached.Events) > 0 && len(cached.Away.Players) > 0 && len(cached.Home.Players) > 0 {
				ttl = 12 * time.Hour
				if len(cached.Clips) == 0 {
					ttl = 5 * time.Minute
				}
			}
			if age := time.Since(cached.At); age >= 0 && age < ttl {
				return cached, nil
			}
		}
	}
	r, err := a.getStats(slug, id)
	if err != nil {
		if !cached.At.IsZero() {
			cached.Stale = true
			return cached, nil
		}
		return Recap{}, err
	}
	fillMissing(&r, cached)
	if db != nil {
		if buf, e := json.Marshal(r); e == nil {
			_, _ = db.Exec("INSERT OR REPLACE INTO recaps(id,payload) VALUES(?,?)", id, buf)
		}
	}
	return r, nil
}
func requestRecap(slug, id, view string) (Recap, error) {
	req, err := http.NewRequest("GET", "https://www.nba.com/game/"+strings.ToLower(slug)+"/"+view, nil)
	if err != nil {
		return Recap{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	res, err := scoreClient.Do(req)
	if err != nil {
		return Recap{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return Recap{}, errors.New("NBA game unavailable")
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 10<<20))
	if err != nil {
		return Recap{}, err
	}
	return parseRecap(raw, id)
}
