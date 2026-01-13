package utils

import (
	"fmt"
	"main/models"
	"strings"
)

func ParseConnections(line string, Result *models.Result) {
	link := strings.Split(line, "-")
	if len(link) != 2 {
		fmt.Println("ERROR: invalid link format")
	}

	left := link[0]
	right := link[1]

	if left == right {
		fmt.Println("ERROR: you cannot link the room to itself") // to avoid same room link
	}

	leftRoom, ok1 := rooms[left]
	rightRoom, ok2 := rooms[right]
	if !ok1 || !ok2 {
		fmt.Println("ERROR: tunnel refers to unknown room")
	}

	for _, n := range leftRoom.Connections {
		if n.Name == rightRoom.Name {
			fmt.Println("ERROR: this tunnel already exists") // to avoid duplicate links
		}
	}

	leftRoom.Connections = append(leftRoom.Connections, rightRoom)
	rightRoom.Connections = append(rightRoom.Connections, leftRoom)

}
