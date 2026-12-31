package main

import "testing"

func TestIndependentSections(t *testing.T) {
	old := Recap{Away: GameSide{TeamID: 1, Score: 111, Statistics: &BoxStats{Assists: 27}}, Home: GameSide{TeamID: 2, Score: 112, Players: []PlayerLine{{}}}, Events: []ScoreEvent{{Period: 4}}}
	next := Recap{Away: GameSide{TeamID: 1, Score: 111, Players: []PlayerLine{{}}}, Home: GameSide{TeamID: 2, Score: 112}}
	changed := next
	changed.Home.Score++
	fillMissing(&changed, old)
	if changed.Away.Statistics != nil || len(changed.Events) > 0 || len(changed.Home.Players) > 0 {
		t.Fatal("mixed different scores")
	}
	fillMissing(&next, old)
	if next.Away.Statistics == nil || next.Away.Statistics.Assists != 27 || len(next.Away.Players) != 1 || len(next.Home.Players) != 1 || len(next.Events) != 1 {
		t.Fatal("partial update lost a section")
	}
}

func TestLiveParticipation(t *testing.T) {
	raw := []byte(`<script id="__NEXT_DATA__">{"props":{"pageProps":{"game":{"gameId":"0022600471","gameStatus":2,"awayTeam":{"players":[
 {"played":"1","statistics":{"minutes":"PT00M53.00S"}},
 {"played":"0","statistics":{"minutes":"PT00M00.00S"}},
 {"played":0,"status":"INACTIVE","statistics":{"minutes":"PT00M00.00S"}},
 {"played":"1","statistics":{"minutes":"PT00M00.00S"}},
 {"statistics":{"minutes":"25:32"}}]}}}}}</script>`)
	r, err := parseRecap(raw, "0022600471")
	if err != nil || len(r.Away.Players) != 5 {
		t.Fatalf("invalid game: %v", err)
	}
	for i, want := range []string{"00:53", "", "", "00:00", "25:32"} {
		if got := r.Away.Players[i].Statistics.Minutes; got != want {
			t.Errorf("player %d time %q, want %q", i, got, want)
		}
	}
}
