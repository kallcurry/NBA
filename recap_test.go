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
