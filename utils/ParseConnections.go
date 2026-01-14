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
		return
	}

	left := strings.TrimSpace(link[0])
	right := strings.TrimSpace(link[1])

	if left == right {
		fmt.Println("ERROR: you cannot link the room to itself")
		return
	}

	leftRoom, ok1 := rooms[left]
	rightRoom, ok2 := rooms[right]
	if !ok1 || !ok2 {
		fmt.Println("ERROR: tunnel refers to unknown room")
		return
	}

	// check for duplicates
	for _, n := range leftRoom.Connections {
		if n.Name == rightRoom.Name {
			fmt.Println(fmt.Printf("ERROR: %q this tunnel already exists.", n.Name))
			return
		}
	}
	leftRoom.Connections = append(leftRoom.Connections, rightRoom)
	rightRoom.Connections = append(rightRoom.Connections, leftRoom)
}
