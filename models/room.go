package models

// for the lines where:
//   a    0   2
// name   x   y

type Room struct {
	Name        string
	X           int
	Y           int
	Connections []*Room
}
