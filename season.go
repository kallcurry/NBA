package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"
)

var slugs = []string{"hawks", "celtics", "cavaliers", "pelicans", "bulls", "mavericks", "nuggets", "warriors", "rockets", "clippers", "lakers", "heat", "bucks", "timberwolves", "nets", "knicks", "magic", "pacers", "sixers", "suns", "blazers", "kings", "spurs", "thunder", "raptors", "jazz", "grizzlies", "wizards", "pistons", "hornets"}

type SeriesGame struct {
	ID, Label, Text              string
	A, B, AScore, BScore, Status int
}
type Result struct {
	ID, Date               string
	Opponent, For, Against int
	Won                    bool
}
type Record struct {
	Roster                             []Member
	ID, Rank, Wins, Losses             int
	Season                             string
	Points, Allowed, Rebounds, Assists *float64
	LastTen                            []Result
	Playoffs                           []SeriesGame
	At                                 time.Time
	Stale                              bool
}
type teamPage struct {
	Roster []Member
	Info   struct {
		ID     int    `json:"TEAM_ID"`
		Season string `json:"SEASON_YEAR"`
		Rank   int    `json:"CONF_RANK"`
		W, L   int
	}
	Ranks struct {
		Points   *float64 `json:"PTS_PG"`
		Allowed  *float64 `json:"OPP_PTS_PG"`
		Rebounds *float64 `json:"REB_PG"`
		Assists  *float64 `json:"AST_PG"`
	}
	Schedule []struct {
		GameID, GameLabel, SeriesText, GameDateTimeUTC string
		GameStatus                                     int
		AwayTeam, HomeTeam                             struct{ TeamID, Score int }
	}
}

func parseTeam(raw []byte, id int) (Record, error) {
	_, s, ok := bytes.Cut(raw, []byte(`id="__NEXT_DATA__"`))
	if !ok {
		return Record{}, errors.New("missing team page")
	}
	_, s, _ = bytes.Cut(s, []byte(">"))
	s, _, _ = bytes.Cut(s, []byte("</script>"))
	var page struct {
		Props struct{ PageProps struct{ Team teamPage } }
	}
	if err := json.Unmarshal(s, &page); err != nil {
		return Record{}, err
	}
	t := page.Props.PageProps.Team
	i := t.Info
	if i.ID != id+1610612700 || len(i.Season) != 7 || i.Rank < 0 || i.Rank > 15 || i.W < 0 || i.L < 0 {
		return Record{}, errors.New("invalid NBA team")
	}
	r := Record{ID: id, Season: i.Season, Rank: i.Rank, Wins: i.W, Losses: i.L, Points: t.Ranks.Points, Allowed: t.Ranks.Allowed, Rebounds: t.Ranks.Rebounds, Assists: t.Ranks.Assists, At: time.Now().UTC()}
	seen := make(map[int]bool)
	for _, p := range t.Roster {
		if p.TeamID == i.ID && p.ID > 0 && p.Name != "" && !seen[p.ID] {
			r.Roster = append(r.Roster, p)
			seen[p.ID] = true
		}
	}
	used := map[string]bool{}
	for _, g := range t.Schedule {
		if !gameID.MatchString(g.GameID) || g.GameID[3:5] != i.Season[2:4] {
			continue
		}
		a, b := g.AwayTeam, g.HomeTeam
		if a.TeamID != i.ID && b.TeamID != i.ID {
			continue
		}
		if g.GameID[:3] == "002" && g.GameStatus == 3 && a.Score != b.Score {
			start, err := time.Parse(time.RFC3339, g.GameDateTimeUTC)
			us, them := a, b
			if us.TeamID != i.ID {
				us, them = them, us
			}
			if err == nil && !used[g.GameID] && them.TeamID >= 1610612737 && them.TeamID <= 1610612766 && them.TeamID != i.ID {
				used[g.GameID] = true
				r.LastTen = append(r.LastTen, Result{g.GameID, start.In(beijing).Format(time.DateOnly), them.TeamID - 1610612700, us.Score, them.Score, us.Score > them.Score})
			}
		}
		if (g.GameID[:3] == "004" || g.GameID[:3] == "005") && a.TeamID >= 1610612737 && a.TeamID <= 1610612766 && b.TeamID >= 1610612737 && b.TeamID <= 1610612766 {
			r.Playoffs = append(r.Playoffs, SeriesGame{g.GameID, g.GameLabel, g.SeriesText, a.TeamID - 1610612700, b.TeamID - 1610612700, a.Score, b.Score, g.GameStatus})
		}
	}
	sort.SliceStable(r.LastTen, func(i, j int) bool { return r.LastTen[i].Date < r.LastTen[j].Date })
	if len(r.LastTen) > 10 {
		r.LastTen = r.LastTen[len(r.LastTen)-10:]
	}
	return r, nil
}

var profileLocks [30]sync.Mutex

func (a *App) Profile(id int) (Record, error) {
	if id < 37 || id > 66 {
		return Record{}, errors.New("invalid team")
	}
	lock := &profileLocks[id-37]
	lock.Lock()
	defer lock.Unlock()
	db := a.scores.db
	var cached Record
	if db != nil {
		var data []byte
		if db.QueryRow("SELECT payload FROM profiles WHERE id=?", id).Scan(&data) == nil {
			if err := json.Unmarshal(data, &cached); err != nil {
				// Older profiles stored booleans without game IDs. Never link partially decoded results.
				cached.LastTen = nil
			} else if age := time.Since(cached.At); cached.ID == id && len(cached.Roster) > 0 && age >= 0 && age < 30*time.Minute {
				return cached, nil
			}
		}
	}
	r, err := fetchProfile(id)
	if err != nil {
		if cached.ID == id && cached.Season != "" {
			cached.Stale = true
			return cached, nil
		}
		return Record{}, err
	}
	if db != nil {
		if data, e := json.Marshal(r); e == nil {
			_, _ = db.Exec("INSERT OR REPLACE INTO profiles(id,payload) VALUES(?,?)", id, data)
		}
	}
	return r, nil
}
func fetchProfile(id int) (Record, error) {
	url := "https://www.nba.com/team/" + strconv.Itoa(id+1610612700) + "/" + slugs[id-37]
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Record{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	res, err := nbaClient.Do(req)
	if err != nil {
		return Record{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return Record{}, fmt.Errorf("NBA HTTP %d", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 6<<20))
	if err != nil {
		return Record{}, err
	}
	return parseTeam(raw, id)
}
