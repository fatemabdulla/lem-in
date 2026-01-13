package models

type Result struct {
	NumberOfAnts int
	Rooms        map[string] Room
	StartRoom    string
	EndRoom      string
}
