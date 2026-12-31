package main

import "encoding/json"

// Team profiles and game box scores describe different points in time.
// A trade should never move an old box score to a player's new team.
type Member struct {
	ID         int `json:"PLAYER_ID"`
	TeamID     int
	Name       string `json:"PLAYER"`
	Number     string `json:"NUM"`
	Position   string
	Height     string
	Weight     string
	Age        int
	Experience string `json:"EXP"`
}

type PlayerLine struct {
	Played                                                     json.RawMessage
	Status                                                     string
	PersonID                                                   int
	FirstName, FamilyName, NameI, Position, JerseyNum, Comment string
	Statistics                                                 *PlayerStats
}

type PlayerStats struct {
	Minutes                                                                                                             string
	Points, ReboundsTotal, Assists, Steals, Blocks, Turnovers, FoulsPersonal, PlusMinusPoints                           *int
	FieldGoalsMade, FieldGoalsAttempted, ThreePointersMade, ThreePointersAttempted, FreeThrowsMade, FreeThrowsAttempted *int
}
