package models

type Result struct {
	NumberOfAnts    int
	Rooms           map[string]*Room
	StartRoom       *Room
	EndRoom         *Room
	ConnectionsList map[string][]string
}
