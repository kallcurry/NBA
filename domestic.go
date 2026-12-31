package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const qqBase = "https://matchweb.sports.qq.com"
const hpBase = "https://nba.hupu.com"

var unavailable = errors.New("no verified game snapshot")
var cnTeams = func() map[string]int {
	m := map[string]int{"小牛": 1610612742, "快艇": 1610612746, "篮网队": 1610612751}
	for i, n := range strings.Fields("老鹰 凯尔特人 骑士 鹈鹕 公牛 独行侠 掘金 勇士 火箭 快船 湖人 热火 雄鹿 森林狼 篮网 尼克斯 魔术 步行者 76人 太阳 开拓者 国王 马刺 雷霆 猛龙 爵士 灰熊 奇才 活塞 黄蜂") {
		m[n] = 1610612737 + i
	}
	return m
}()

func publicData(url string) ([]byte, error) {
	req, e := http.NewRequest("GET", url, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	res, e := scoreClient.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, unavailable
	}
	return io.ReadAll(io.LimitReader(res.Body, 4<<20))
}
func number(s string) *int {
	n, e := strconv.Atoi(strings.TrimSpace(s))
	if e != nil {
		return nil
	}
	return &n
}
func count(s string) int {
	v := number(s)
	if v == nil || *v < 0 {
		return -1
	}
	return *v
}
func shots(s string) (*int, *int) {
	a, b, ok := strings.Cut(strings.ReplaceAll(s, "-", "/"), "/")
	if !ok || count(a) < 0 || count(b) < count(a) {
		return nil, nil
	}
	return number(a), number(b)
}

var periodRE = regexp.MustCompile(`第?([一二三四1234])节|加时([0-9]*)`)
var minuteRE = regexp.MustCompile(`[0-9]{1,2}:[0-9]{2}(?:\.[0-9]+)?`)

func phase(g *Game, desc string) {
	g.GameStatusText = desc
	if g.GameStatus == 1 {
		return
	}
	if strings.Contains(desc, "中场") || strings.Contains(desc, "第二节结束") {
		g.Period = 2
		g.GameStatusText = "Halftime"
		return
	}
	if p := periodRE.FindStringSubmatch(desc); p != nil {
		if p[1] == "" {
			g.Period = 4 + max(1, count(p[2]))
		} else {
			g.Period = map[string]int{"1": 1, "2": 2, "3": 3, "4": 4, "一": 1, "二": 2, "三": 3, "四": 4}[p[1]]
		}
	}
	if g.GameStatus == 3 {
		g.Period = max(4, g.Period)
	} else {
		g.GameClock = minuteRE.FindString(desc)
	}
}

type qqGame struct{ CompetitionID, Mid, LeftName, RightName, LeftGoal, RightGoal, StartTime, MatchPeriod, ExtraQuarterDesc string }

func qqSchedule(raw []byte, date string) ([]Game, error) {
	var data struct {
		Code int
		Data map[string][]qqGame
	}
	if json.Unmarshal(raw, &data) != nil || data.Code != 0 {
		return nil, unavailable
	}
	var games []Game
	for _, t := range data.Data[date] {
		if t.CompetitionID != "100000" {
			continue
		}
		id, ok := strings.CutPrefix(t.Mid, "100000:1")
		tip, e := time.ParseInLocation(time.DateTime, t.StartTime, beijing)
		g := Game{GameID: id, GameTimeUTC: tip.UTC(), AwayTeam: Team{TeamID: cnTeams[t.LeftName]}, HomeTeam: Team{TeamID: cnTeams[t.RightName]}, GameStatus: count(t.MatchPeriod) + 1, Source: "腾讯体育"}
		if !ok || !gameID.MatchString(id) || e != nil || tip.Format(time.DateOnly) != date || g.AwayTeam.TeamID == 0 || g.HomeTeam.TeamID == 0 || g.HomeTeam.TeamID == g.AwayTeam.TeamID || g.GameStatus < 1 || g.GameStatus > 3 {
			return nil, unavailable
		}
		if g.GameStatus > 1 {
			g.AwayTeam.Score = count(t.LeftGoal)
			g.HomeTeam.Score = count(t.RightGoal)
			if g.AwayTeam.Score < 0 || g.HomeTeam.Score < 0 {
				return nil, unavailable
			}
		}
		phase(&g, t.ExtraQuarterDesc)
		games = append(games, g)
	}
	if len(games) == 0 {
		return nil, unavailable
	}
	return games, nil
}

type qqPlayer struct {
	EnName, PlayerID string
	Row              []string
}

func qqSide(team int, score int, players []qqPlayer) (GameSide, error) {
	side := GameSide{TeamID: team, Score: score}
	if score < 0 {
		return side, unavailable
	}
	for _, v := range players {
		r := v.Row
		if len(r) != 14 {
			continue
		}
		st := &PlayerStats{Points: number(r[3]), ReboundsTotal: number(r[4]), Assists: number(r[5]), Steals: number(r[9]), Blocks: number(r[10]), Turnovers: number(r[11]), FoulsPersonal: number(r[12]), PlusMinusPoints: number(r[13])}
		st.FieldGoalsMade, st.FieldGoalsAttempted = shots(r[6])
		st.ThreePointersMade, st.ThreePointersAttempted = shots(r[7])
		st.FreeThrowsMade, st.FreeThrowsAttempted = shots(r[8])
		if r[1] == "统计" {
			if count(r[3]) != score {
				return side, unavailable
			}
			side.Statistics = totals(st, -1)
			continue
		}
		if count(v.PlayerID) <= 0 {
			continue
		}
		m, s, ok := strings.Cut(r[2], "'")
		if ok && count(m) >= 0 && count(s) >= 0 && count(s) < 60 && (count(m)+count(s) > 0 || count(r[3]) > 0) {
			st.Minutes = fmt.Sprintf("%02d:%02d", count(m), count(s))
		}
		name := v.EnName
		if name == "" {
			name = r[1]
		}
		side.Players = append(side.Players, PlayerLine{PersonID: -count(v.PlayerID), NameI: name, JerseyNum: r[0], Statistics: st})
	}
	if side.Statistics == nil || len(side.Players) == 0 {
		return side, unavailable
	}
	return side, nil
}
func totals(s *PlayerStats, off int) *BoxStats {
	for _, p := range []*int{s.FieldGoalsMade, s.FieldGoalsAttempted, s.ThreePointersMade, s.ThreePointersAttempted, s.FreeThrowsMade, s.FreeThrowsAttempted, s.ReboundsTotal, s.Assists, s.Steals, s.Blocks, s.Turnovers, s.FoulsPersonal} {
		if p == nil || *p < 0 {
			return nil
		}
	}
	return &BoxStats{*s.FieldGoalsMade, *s.FieldGoalsAttempted, *s.ThreePointersMade, *s.ThreePointersAttempted, *s.FreeThrowsMade, *s.FreeThrowsAttempted, *s.ReboundsTotal, off, *s.Assists, *s.Steals, *s.Blocks, *s.Turnovers, *s.FoulsPersonal}
}
func qqDetail(raw []byte, g Game) (Recap, error) {
	var doc struct {
		Code int
		Data struct {
			TeamInfo    qqGame
			PlayerStats struct{ Left, Right []qqPlayer }
			PeriodGoals struct{ Rows [][]string }
		}
	}
	d := &doc.Data
	if json.Unmarshal(raw, &doc) != nil || doc.Code != 0 {
		return Recap{}, unavailable
	}
	t := d.TeamInfo
	tip, e := time.ParseInLocation(time.DateTime, t.StartTime, beijing)
	if e != nil || !tip.Equal(g.GameTimeUTC) || t.CompetitionID != "100000" || cnTeams[t.LeftName] != g.AwayTeam.TeamID || cnTeams[t.RightName] != g.HomeTeam.TeamID || t.MatchPeriod != "1" && t.MatchPeriod != "2" {
		return Recap{}, unavailable
	}
	a, e := qqSide(g.AwayTeam.TeamID, count(t.LeftGoal), d.PlayerStats.Left)
	if e != nil {
		return Recap{}, e
	}
	b, e := qqSide(g.HomeTeam.TeamID, count(t.RightGoal), d.PlayerStats.Right)
	if e != nil {
		return Recap{}, e
	}
	r := Recap{Away: a, Home: b, At: time.Now().UTC(), Final: t.MatchPeriod == "2", Source: "腾讯体育"}
	if len(d.PeriodGoals.Rows) == 2 {
		r.Splits = periodScores(d.PeriodGoals.Rows, a.Score, b.Score)
	}
	return r, nil
}
func periodScores(rows [][]string, a, b int) [][]int {
	var splits [][]int
	for i, row := range rows {
		if len(row) < 3 {
			return nil
		}
		var q []int
		sum := 0
		for _, v := range row[1 : len(row)-1] {
			if v == "" || v == "-" {
				v = "0"
			}
			n := count(v)
			if n < 0 {
				return nil
			}
			sum += n
			q = append(q, n)
		}
		if sum != []int{a, b}[i] {
			return nil
		}
		splits = append(splits, q)
	}
	if len(splits) != 2 || len(splits[0]) != len(splits[1]) {
		return nil
	}
	return splits
}
