package main

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"
)

var (
	hpRow    = regexp.MustCompile("(?s)<tr[^>]*>.*?</tr>")
	hpCell   = regexp.MustCompile("(?s)<t[dh][^>]*>(.*?)</t[dh]>")
	hpTags   = regexp.MustCompile("<[^>]*>")
	hpBox    = regexp.MustCompile("/games/boxscore/([0-9]{1,9})")
	hpLabel  = regexp.MustCompile(`/teams/[a-z0-9_-]+"[^>]*>([^<>]+)</a>`)
	hpNum    = regexp.MustCompile(`class="num[^"]*">([0-9]+)</span>`)
	hpStatus = regexp.MustCompile(`(?s)<span class="b">(.*?)</span>`)
	hpPlayer = regexp.MustCompile(`/players/[^"]*-([0-9]+)\.html`)
)

func capture(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}
func plain(s string) string {
	return strings.TrimSpace(html.UnescapeString(hpTags.ReplaceAllString(s, "")))
}
func cells(s string) []string {
	var out []string
	for _, m := range hpCell.FindAllStringSubmatch(s, -1) {
		out = append(out, plain(m[1]))
	}
	return out
}
func hpTimes(s string) map[string]string {
	times := map[string]string{}
	for _, row := range hpRow.FindAllString(s, -1) {
		if id := capture(hpBox, row); id != "" {
			times[id] = minuteRE.FindString(row)
		}
	}
	return times
}
func hpSchedule(raw []byte, date string, starts map[string]string) ([]Game, error) {
	s := string(raw)
	if !strings.Contains(s, `class="table_list_l" date="`+date+`"`) {
		return nil, unavailable
	}
	var games []Game
	for _, part := range strings.Split(s, `<div class="list_box">`)[1:] {
		top, _, _ := strings.Cut(part, `<p class="tips">`)
		names := hpLabel.FindAllStringSubmatch(top, 2)
		id := capture(hpBox, part)
		desc := plain(capture(hpStatus, top))
		if len(names) != 2 || id == "" {
			return nil, unavailable
		}
		g := Game{GameID: fmt.Sprintf("9%09d", count(id)), HupuID: id, Source: "虎扑", AwayTeam: Team{TeamID: cnTeams[strings.TrimSpace(names[0][1])]}, HomeTeam: Team{TeamID: cnTeams[strings.TrimSpace(names[1][1])]}}
		if g.HomeTeam.TeamID == 0 || g.AwayTeam.TeamID == 0 || g.AwayTeam.TeamID == g.HomeTeam.TeamID {
			return nil, unavailable
		}
		start := starts[id]
		switch {
		case strings.Contains(desc, "未开始"):
			g.GameStatus = 1
			start = minuteRE.FindString(desc)
		case strings.Contains(desc, "进行中"):
			g.GameStatus = 2
		case strings.Contains(desc, "已结束"):
			g.GameStatus = 3
		default:
			return nil, unavailable
		}
		tip, e := time.ParseInLocation("2006-01-02 15:04", date+" "+start, beijing)
		if e != nil {
			return nil, unavailable
		}
		g.GameTimeUTC = tip.UTC()
		if g.GameStatus > 1 {
			scores := hpNum.FindAllStringSubmatch(top, 2)
			if len(scores) != 2 {
				return nil, unavailable
			}
			g.AwayTeam.Score = count(scores[0][1])
			g.HomeTeam.Score = count(scores[1][1])
		}
		phase(&g, desc)
		games = append(games, g)
	}
	if len(games) == 0 {
		return nil, unavailable
	}
	return games, nil
}
func hpSide(raw, loc string, team int) (GameSide, error) {
	side := GameSide{TeamID: team}
	_, s, ok := strings.Cut(raw, `id="J_`+loc+`_content"`)
	if !ok {
		return side, unavailable
	}
	s, _, _ = strings.Cut(s, "</table>")
	starter := true
	for _, row := range hpRow.FindAllString(s, -1) {
		r := cells(row)
		if len(r) == 0 {
			continue
		}
		if r[0] == "替补" {
			starter = false
			continue
		}
		if len(r) != 16 {
			continue
		}
		st := &PlayerStats{Points: number(r[14]), ReboundsTotal: number(r[8]), Assists: number(r[9]), Steals: number(r[11]), Blocks: number(r[13]), Turnovers: number(r[12]), FoulsPersonal: number(r[10]), PlusMinusPoints: number(r[15])}
		st.FieldGoalsMade, st.FieldGoalsAttempted = shots(r[3])
		st.ThreePointersMade, st.ThreePointersAttempted = shots(r[4])
		st.FreeThrowsMade, st.FreeThrowsAttempted = shots(r[5])
		if r[0] == "统计" {
			side.Score = count(r[14])
			side.Statistics = totals(st, count(r[6]))
			break
		}
		id := count(capture(hpPlayer, row))
		if id <= 0 {
			continue
		}
		if count(r[2]) > 0 || count(r[14]) > 0 || starter {
			st.Minutes = r[2] + " 分"
		}
		p := PlayerLine{PersonID: -100000000 - id, NameI: r[0], Statistics: st}
		if starter {
			p.Position = r[1]
		}
		side.Players = append(side.Players, p)
	}
	if side.Statistics == nil || side.Score < 0 || len(side.Players) == 0 {
		return side, unavailable
	}
	return side, nil
}
func hpDetail(raw []byte, g Game) (Recap, error) {
	s := string(raw)
	if g.HupuID == "" || !strings.Contains(s, `match_id: "`+g.HupuID+`"`) || !strings.Contains(s, g.GameTimeUTC.In(beijing).Format("2006年01月02日 15:04")) && !strings.Contains(s, g.GameTimeUTC.In(beijing).Format("2006年1月2日 15:04")) {
		return Recap{}, unavailable
	}
	var rows [][]string
	for _, loc := range []string{"away", "home"} {
		_, rest, _ := strings.Cut(s, `class="`+loc+`_score">`)
		row, _, _ := strings.Cut(rest, "</tr>")
		r := cells(row)
		if len(r) < 3 {
			return Recap{}, unavailable
		}
		rows = append(rows, r)
	}
	if cnTeams[rows[0][0]] != g.AwayTeam.TeamID || cnTeams[rows[1][0]] != g.HomeTeam.TeamID {
		return Recap{}, unavailable
	}
	a, e := hpSide(s, "away", g.AwayTeam.TeamID)
	if e != nil {
		return Recap{}, e
	}
	b, e := hpSide(s, "home", g.HomeTeam.TeamID)
	if e != nil {
		return Recap{}, e
	}
	return Recap{Source: "虎扑", At: time.Now().UTC(), Final: g.GameStatus == 3, Away: a, Home: b, Splits: periodScores(rows, a.Score, b.Score)}, nil
}
