package pathfinding

import "main/models"

// FindAllPaths finds the best set of disjoint paths (maximizing path count, then minimizing total turns)
func FindAllPaths(start, end *models.Room, rooms map[string]*models.Room) [][]string {
	// Find all possible paths with reasonable length limit
	allPossiblePaths := findAllPossiblePaths(start, end, rooms, 15)

	if len(allPossiblePaths) == 0 {
		return nil
	}

	// Find the best combination of disjoint paths
	bestPaths := findBestDisjointCombination(allPossiblePaths)

	return bestPaths
}

// findAllPossiblePaths uses DFS to find all paths up to a maximum length
func findAllPossiblePaths(start, end *models.Room, rooms map[string]*models.Room, maxLength int) [][]string {
	var allPaths [][]string
	visited := make(map[string]bool)
	currentPath := []string{start.Name}
	visited[start.Name] = true

	var dfs func(currentRoom string, depth int)
	dfs = func(currentRoom string, depth int) {
		if depth > maxLength {
			return
		}

		if currentRoom == end.Name {
			// Found a complete path
			pathCopy := make([]string, len(currentPath))
			copy(pathCopy, currentPath)
			allPaths = append(allPaths, pathCopy)
			return
		}

		room := rooms[currentRoom]
		for _, neighbor := range room.Connections {
			if !visited[neighbor.Name] {
				visited[neighbor.Name] = true
				currentPath = append(currentPath, neighbor.Name)

				dfs(neighbor.Name, depth+1)

				currentPath = currentPath[:len(currentPath)-1]
				visited[neighbor.Name] = false
			}
		}
	}

	dfs(start.Name, 0)
	return allPaths
}

// findBestDisjointCombination finds the combination that maximizes path count
func findBestDisjointCombination(allPaths [][]string) [][]string {
	// Sort paths by length to try shorter paths first in combinations
	sortPathsByLength(allPaths)

	var bestCombination [][]string
	bestScore := 0

	// Try different combinations starting with each path
	for i := 0; i < len(allPaths); i++ {
		combination := findDisjointPathsStartingWith(allPaths, i)
		score := len(combination)

		// Prefer combinations with more paths
		if score > bestScore {
			bestScore = score
			bestCombination = combination
		}
	}

	return bestCombination
}

// findDisjointPathsStartingWith greedily finds disjoint paths starting with a specific path
func findDisjointPathsStartingWith(allPaths [][]string, startIndex int) [][]string {
	var result [][]string
	usedRooms := make(map[string]bool)

	// Start with the specified path
	firstPath := allPaths[startIndex]
	result = append(result, firstPath)
	for i := 1; i < len(firstPath)-1; i++ {
		usedRooms[firstPath[i]] = true
	}

	// Try to add more paths
	for i := 0; i < len(allPaths); i++ {
		if i == startIndex {
			continue
		}

		path := allPaths[i]
		if canAddPath(path, usedRooms) {
			result = append(result, path)
			for j := 1; j < len(path)-1; j++ {
				usedRooms[path[j]] = true
			}
		}
	}

	return result
}

// canAddPath checks if a path can be added without conflicts
func canAddPath(path []string, usedRooms map[string]bool) bool {
	for i := 1; i < len(path)-1; i++ {
		if usedRooms[path[i]] {
			return false
		}
	}
	return true
}

// sortPathsByLength sorts paths by length (shortest first)
func sortPathsByLength(paths [][]string) {
	for i := 0; i < len(paths); i++ {
		for j := i + 1; j < len(paths); j++ {
			if len(paths[i]) > len(paths[j]) {
				paths[i], paths[j] = paths[j], paths[i]
			}
		}
	}
}

// findShortestPath uses BFS to find the shortest path avoiding excluded rooms
func findShortestPath(start, end *models.Room, rooms map[string]*models.Room, excluded map[string]bool) []string {
	type QueueItem struct {
		RoomName string
		Path     []string
	}

	queue := []QueueItem{{RoomName: start.Name, Path: []string{start.Name}}}
	visited := make(map[string]bool)
	visited[start.Name] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current.RoomName == end.Name {
			return current.Path
		}

		room := rooms[current.RoomName]

		for _, neighbor := range room.Connections {
			if visited[neighbor.Name] {
				continue
			}

			if excluded[neighbor.Name] && neighbor.Name != end.Name {
				continue
			}

			visited[neighbor.Name] = true

			newPath := make([]string, len(current.Path))
			copy(newPath, current.Path)
			newPath = append(newPath, neighbor.Name)

			queue = append(queue, QueueItem{
				RoomName: neighbor.Name,
				Path:     newPath,
			})
		}
	}

	return nil
}

// FindPathWithExclusions finds a path avoiding certain rooms using BFS
func FindPathWithExclusions(start, end *models.Room, rooms map[string]*models.Room, excluded map[string]bool) []string {
	return findShortestPath(start, end, rooms, excluded)
}

func contains(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}
