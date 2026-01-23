package pathfinding

import "main/models"

// FindAllPaths finds multiple disjoint paths from start to end
func FindAllPaths(start, end *models.Room, rooms map[string]*models.Room) [][]string {
	var allPaths [][]string
	usedRooms := make(map[string]bool)

	for {
		path := FindPathWithExclusions(start, end, rooms, usedRooms)
		if path == nil {
			break
		}

		allPaths = append(allPaths, path)

		// Mark intermediate rooms as used (optional for disjoint paths)
		for i := 1; i < len(path)-1; i++ {
			usedRooms[path[i]] = true
		}
	}

	return allPaths
}

// FindPathWithExclusions finds a path avoiding certain rooms using BFS
func FindPathWithExclusions(start, end *models.Room, rooms map[string]*models.Room, excluded map[string]bool) []string {
	type QueueItem struct {
		RoomName string
		Path     []string
	}

	queue := []QueueItem{{RoomName: start.Name, Path: []string{start.Name}}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current.RoomName == end.Name {
			return current.Path
		}

		room := rooms[current.RoomName]

		for _, neighbor := range room.Connections {
			// Skip if this neighbor is "used" in disjoint path mode, unless it's the end
			if excluded[neighbor.Name] && neighbor.Name != end.Name {
				continue
			}

			// Skip if neighbor already exists in this path to avoid cycles
			if contains(current.Path, neighbor.Name) {
				continue
			}

			// Create a new path including this neighbor
			newPath := append([]string{}, current.Path...)
			newPath = append(newPath, neighbor.Name)

			queue = append(queue, QueueItem{
				RoomName: neighbor.Name,
				Path:     newPath,
			})
		}
	}

	return nil
}

// Helper to check if a slice contains a string
func contains(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}
