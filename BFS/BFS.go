package pathfinding

import "main/models"

// FindAllPaths finds multiple disjoint paths from start to end
func FindAllPaths(start, end *models.Room, rooms map[string]*models.Room) [][]string {
	var allPaths [][]string
	usedRooms := make(map[string]bool)

	// Keep finding paths until no more exist
	for {
		path := FindPathWithExclusions(start, end, rooms, usedRooms)
		if path == nil {
			break
		}

		allPaths = append(allPaths, path)

		// Mark intermediate rooms as used (not start/end)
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
			// Skip if visited or excluded (unless it's the end room)
			if visited[neighbor.Name] || (excluded[neighbor.Name] && neighbor.Name != end.Name) {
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
