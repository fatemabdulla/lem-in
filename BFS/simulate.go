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

	for {
		turnMoves := simulateTurn(ants)

		if turnMoves == "" {
			break
		}

		output = append(output, turnMoves)

		allFinished = true
		for _, ant := range ants {
			if !ant.Finished {
				allFinished = false
				break
			}
		}

		if allFinished {
			break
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

	for i := len(ants) - 1; i >= 0; i-- {
		ant := ants[i]

		if ant.Finished {
			continue
		}

		nextPos := ant.Position + 1
		if nextPos >= len(ant.Path) {
			continue
		}

		current := ant.Path[ant.Position]
		next := ant.Path[nextPos]
		tunnel := getTunnelKey(current, next)

		isFromStart := ant.Position == 0
		isEnd := nextPos == len(ant.Path)-1

		if !usedTunnels[tunnel] &&
			(isFromStart || isEnd || !occupiedRooms[next]) {

			ant.Position = nextPos
			usedTunnels[tunnel] = true

			if !isEnd {
				occupiedRooms[next] = true
			}

			moves = append(moves, fmt.Sprintf("L%d-%s", ant.ID, next))

			if isEnd {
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
