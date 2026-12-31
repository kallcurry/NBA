package main

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDomesticFailover(t *testing.T) {
	day, _ := time.ParseInLocation(time.DateOnly, "2026-12-31", beijing)
	f := feed{sources: &sources{get: func(url string) ([]byte, error) {
		if strings.HasPrefix(url, qqBase) {
			return []byte(`{"code":0,"data":{"2026-12-31":[{"competitionId":"100000","mid":"100000:10022600471","leftName":"鹈鹕","rightName":"活塞","leftGoal":"57","rightGoal":"54","startTime":"2026-12-31 08:00:00","extraQuarterDesc":"中场休息","matchPeriod":"1"}]}}`), nil
		}
		return nil, unavailable
	}}, cache: map[string]snapshot{}, fetch: func(string) ([]Game, error) { return nil, errors.New("offline") }}
	b := f.board(day)
	if b.Stale || len(b.Games) != 1 || b.Games[0].GameID != "0022600471" || b.Games[0].AwayTeam.Score != 57 || b.Games[0].Period != 2 {
		t.Fatal(b)
	}
}
func TestLiveChinaOnly(t *testing.T) {
	if os.Getenv("COURTSIDE_TEST_CHINA") == "" {
		t.Skip("optional network verification")
	}
	day, _ := time.ParseInLocation(time.DateOnly, "2026-12-30", beijing)
	for _, host := range []string{qqBase, hpBase} {
		f := &feed{sources: &sources{get: func(url string) ([]byte, error) {
			if !strings.HasPrefix(url, host+"/") {
				return nil, unavailable
			}
			return publicData(url)
		}}, cache: map[string]snapshot{}, fetch: func(string) ([]Game, error) { return nil, unavailable }}
		a := App{scores: f}
		b := f.board(day)
		if b.Stale || len(b.Games) != 9 {
			t.Fatal(host, b)
		}
		found := false
		for _, g := range b.Games {
			if g.AwayTeam.TeamID != 1610612741 {
				continue
			}
			found = true
			r, e := a.Recap("chi-vs-atl-" + g.GameID)
			if e != nil || !matchStats(r, g) || r.Away.Score != 111 || r.Home.Score != 112 || len(r.Splits) != 2 {
				t.Fatalf("%s %s %v %d %d", host, g.GameID, e, r.Away.Score, r.Home.Score)
			}
			t.Log(host, g.GameID, r.Source, len(r.Away.Players), len(r.Home.Players), r.Splits)
		}
		if !found {
			t.Fatal("missing game")
		}
	}
}
func TestDomesticDetail(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"teamInfo":{"competitionId":"100000","matchPeriod":"1","startTime":"2026-12-31 08:00:00","leftName":"鹈鹕","rightName":"活塞","leftGoal":"3","rightGoal":"0"},
 "playerStats":{"left":[{"enName":"Guard","playerId":"101","row":["7","球员","1'2","3","1","0","1/1","1/1","0/0","0","0","0","0","3"]},{"row":["","统计","-","3","1","0","1/1","1/1","0/0","0","0","0","0","-"]}],
 "right":[{"enName":"Forward","playerId":"102","row":["8","球员","1'2","0","0","0","0/1","0/1","0/0","0","0","0","0","-3"]},{"row":["","统计","-","0","0","0","0/1","0/1","0/0","0","0","0","0","-"]}]},
 "periodGoals":{"rows":[["-","3","0","0","0","3"],["-","0","0","0","0","0"]]}}}`)
	g := Game{GameTimeUTC: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), AwayTeam: Team{TeamID: 1610612740, Score: 3}, HomeTeam: Team{TeamID: 1610612765}, GameStatus: 2}
	r, e := qqDetail(raw, g)
	if e != nil || !matchStats(r, g) || r.Away.Statistics.ThreePointersMade != 1 || r.Away.Players[0].Statistics.Minutes != "01:02" || len(r.Splits) != 2 {
		t.Fatal(r, e)
	}
	g.HomeTeam, g.AwayTeam = g.AwayTeam, g.HomeTeam
	if _, e := qqDetail(raw, g); e == nil {
		t.Fatal("reversed match")
	}
	if periodScores([][]string{{"-", "2", "3"}, {"-", "0", "0"}}, 3, 0) != nil {
		t.Fatal("mixed stale period totals")
	}
}
func TestHupuSchedule(t *testing.T) {
	page := []byte(`<div class="table_list_l" date="2026-12-31"></div><div class="list_box"><span class="num ">51</span><a href="/teams/pelicans">鹈鹕</a><span class="num red">56</span><a href="/teams/pistons">活塞</a><span class="b">进行中<p>第三节剩10:21</p></span><p class="tips"></p><a href="/games/boxscore/169351">直播</a></div>`)
	games, e := hpSchedule(page, "2026-12-31", map[string]string{"169351": "08:00"})
	if e != nil || len(games) != 1 || games[0].GameClock != "10:21" || games[0].Period != 3 || games[0].HomeTeam.Score != 56 {
		t.Fatal(e, games)
	}
	if _, e := hpSchedule(page, "2026-12-30", nil); e == nil {
		t.Fatal("wrong day")
	}
	g := games[0]
	g.Source = "腾讯体育"
	g.Period = 2
	if compatible(Board{snapshot: snapshot{Games: []Game{g}}}, snapshot{Games: games}) {
		t.Fatal("clock rolled back")
	}
}
