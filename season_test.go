package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"image/png"
	"testing"
	"time"
)

func TestSeasonRecord(t *testing.T) {
	raw := []byte(`<script id="__NEXT_DATA__">{"props":{"pageProps":{"team":{"info":{"TEAM_ID":1610612744,"SEASON_YEAR":"2026-27","CONF_RANK":11,"W":16,"L":17},"ranks":{"PTS_PG":112.6},"schedule":[{"gameId":"0022600001","gameStatus":3,"homeTeam":{"teamId":1610612744,"score":99},"awayTeam":{"teamId":1610612741,"score":90}},{"gameId":"0042600101","gameStatus":1,"homeTeam":{"teamId":1610612744},"awayTeam":{"teamId":1610612741}}]}}}}</script>`)
	r, err := parseTeam(raw, 44)
	if err != nil || r.Rank != 11 || r.Wins != 16 || r.Points == nil || *r.Points != 112.6 || len(r.LastTen) != 1 || !r.LastTen[0] || len(r.Playoffs) != 1 {
		t.Fatal(r, err)
	}
	if _, err := parseTeam(raw, 45); err == nil {
		t.Fatal("wrong team accepted")
	}
	if _, err := new(App).Profile(100); err == nil {
		t.Fatal("unrecognised ID accepted")
	}
}
func TestSQLiteReopen(t *testing.T) {
	dir := t.TempDir()
	db, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	f := feed{dir: dir, db: db, cache: map[string]snapshot{}, fetch: func(d string) ([]Game, error) { return parsePage([]byte(payload), d) }}
	if _, ok := f.day("2026-12-29"); !ok {
		t.Fatal("fetch failed")
	}
	record, _ := json.Marshal(Record{ID: 44, Rank: 11, Season: "2026-27", At: time.Now()})
	if _, err = db.Exec("INSERT INTO profiles VALUES(44,?)", record); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	offline := &feed{dir: dir, db: db, cache: map[string]snapshot{}, fetch: func(d string) ([]Game, error) { return nil, errors.New("offline") }}
	if v, ok := offline.day("2026-12-29"); ok || len(v.Games) != 1 || v.Games[0].AwayTeam.Score != 98 {
		t.Fatal(v)
	}
	a := &App{scores: offline}
	if v, err := a.Profile(44); err != nil || v.Rank != 11 {
		t.Fatal(v, err)
	}
}
func TestIcon(t *testing.T) {
	im, e := png.Decode(bytes.NewReader(icon))
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []int{0, 511} {
		for _, y := range []int{0, 511} {
			if _, _, _, a := im.At(x, y).RGBA(); a != 0 {
				t.Fatal("opaque corner")
			}
		}
	}
	if _, _, _, a := im.At(256, 256).RGBA(); a == 0 {
		t.Fatal("empty icon")
	}
}

func TestRecapConsistency(t *testing.T) {
	const header = `<script id="__NEXT_DATA__">{"props":{"pageProps":{"game":{"gameId":"0022600462","gameStatus":3,"awayTeam":{"score":2},"homeTeam":{"score":3}},"playByPlay":{"gameId":"0022600462","actions":[`
	const tail = `]}}}}</script>`
	const first = `{"period":1,"clock":"PT11M11.00S","scoreAway":"2","scoreHome":"0"}`
	const second = `{"period":1,"clock":"PT10M22.00S","scoreAway":"2","scoreHome":"3"}`
	for body, n := range map[string]int{first + "," + second: 2, first: 0, second: 0, second + "," + first: 0, first + "," + first + "," + second: 2} {
		r, e := parseRecap([]byte(header+body+tail), "0022600462")
		if e != nil || len(r.Events) != n {
			t.Fatal(r, e, n)
		}
	}
	if _, err := parseRecap([]byte(header+first+tail), "0022600463"); err == nil {
		t.Fatal("wrong match accepted")
	}
}
