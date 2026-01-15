package utils

import (
	"fmt"
	"main/models"
)

func BuildConnectionsList(res *models.Result) {
	res.ConnectionsList = make(map[string][]string)

	// Initialize adjacency list for all rooms
	for roomName := range res.Rooms {
		res.ConnectionsList[roomName] = []string{}
	}

	// Build adjacency list from connections
	for roomName, room := range res.Rooms {
		for _, neighbor := range room.Connections {
			res.ConnectionsList[roomName] = append(res.ConnectionsList[roomName], neighbor.Name)
		}
	}

}

func PrintGraph(res *models.Result) {
	fmt.Println("\n=== COLONY GRAPH ===")
	fmt.Printf("Number of Ants: %d\n", res.NumberOfAnts)
	fmt.Printf("Start Room: %s\n", res.StartRoom.Name)
	fmt.Printf("End Room: %s\n", res.EndRoom.Name)
	fmt.Printf("Total Rooms: %d\n\n", len(res.Rooms))

	fmt.Println("Adjacency List:")
	for roomName, neighbors := range res.ConnectionsList {
		marker := ""
		if roomName == res.StartRoom.Name {
			marker = " (START)"
		} else if roomName == res.EndRoom.Name {
			marker = " (END)"
		}
		fmt.Printf("%s%s -> %v\n", roomName, marker, neighbors)
	}
}
