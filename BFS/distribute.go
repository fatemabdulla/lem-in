package pathfinding

// DistributeAnts distributes ants across paths optimally
func DistributeAnts(paths [][]string, numAnts int) []int {
	if len(paths) == 0 {
		return nil
	}

	distribution := make([]int, len(paths))

	// Greedy approach: assign ants one by one to path that finishes earliest
	for ant := 0; ant < numAnts; ant++ {
		bestPath := 0
		bestTime := calculateFinishTime(paths[0], distribution[0]+1)

		for i := 1; i < len(paths); i++ {
			time := calculateFinishTime(paths[i], distribution[i]+1)
			if time < bestTime {
				bestTime = time
				bestPath = i
			}
		}

		distribution[bestPath]++
	}

	return distribution
}

// calculateFinishTime calculates when the last ant on this path will arrive
func calculateFinishTime(path []string, numAnts int) int {
	if numAnts == 0 {
		return 0
	}
	pathLength := len(path) - 1 // Don't count start room
	return pathLength + numAnts - 1
}

// CalculateTotalTurns calculates total turns for a distribution
func CalculateTotalTurns(paths [][]string, distribution []int) int {
	maxTurns := 0

	for i, path := range paths {
		if distribution[i] > 0 {
			turns := calculateFinishTime(path, distribution[i])
			if turns > maxTurns {
				maxTurns = turns
			}
		}
	}

	return maxTurns
}
