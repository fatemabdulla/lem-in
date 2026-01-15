package pathfinding

import (
	"fmt"
	"main/models"
	"strings"
)

// SimulateMovement simulates ants moving through the colony
func SimulateMovement(paths [][]string, distribution []int, numAnts int) []string {
	ants := createAnts(paths, distribution, numAnts)

	var output []string
	allFinished := false

	for !allFinished {
		turnMoves := simulateTurn(ants)

		if len(turnMoves) > 0 {
			output = append(output, turnMoves)
		}

		// Check if all ants finished
		allFinished = true
		for _, ant := range ants {
			if !ant.Finished {
				allFinished = false
				break
			}
		}
	}

	return output
}

// createAnts assigns ants to their paths
func createAnts(paths [][]string, distribution []int, numAnts int) []*models.Ant {
	ants := make([]*models.Ant, numAnts)
	antID := 1

	for pathIndex, count := range distribution {
		for i := 0; i < count; i++ {
			ants[antID-1] = &models.Ant{
				ID:       antID,
				Path:     paths[pathIndex],
				Position: 0,
				Finished: false,
			}
			antID++
		}
	}

	return ants
}

// simulateTurn simulates one turn of movement
func simulateTurn(ants []*models.Ant) string {
	occupiedRooms := make(map[string]bool)
	usedTunnels := make(map[string]bool)
	var moves []string

	// Move ants (iterate backwards to prioritize ants closer to end)
	for i := len(ants) - 1; i >= 0; i-- {
		ant := ants[i]

		if ant.Finished {
			continue
		}

		// Try to move ant to next room
		nextPos := ant.Position + 1

		if nextPos >= len(ant.Path) {
			continue
		}

		currentRoom := ant.Path[ant.Position]
		nextRoom := ant.Path[nextPos]
		tunnel := getTunnelKey(currentRoom, nextRoom)

		// Check if move is valid
		if !occupiedRooms[nextRoom] && !usedTunnels[tunnel] {
			// Move ant
			ant.Position = nextPos
			occupiedRooms[nextRoom] = true
			usedTunnels[tunnel] = true

			// Record move
			moves = append(moves, fmt.Sprintf("L%d-%s", ant.ID, nextRoom))

			// Check if ant reached end
			if nextPos == len(ant.Path)-1 {
				ant.Finished = true
			}
		}
	}

	return strings.Join(moves, " ")
}

// getTunnelKey creates a unique key for a tunnel
func getTunnelKey(room1, room2 string) string {
	if room1 < room2 {
		return room1 + "-" + room2
	}
	return room2 + "-" + room1
}
