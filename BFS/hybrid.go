package pathfinding

import "main/models"

func FindBestPathsHybrid(start, end *models.Room, rooms map[string]*models.Room) [][]string {
	var best [][]string

	var dfs func(current [][]string, used map[string]bool)
	dfs = func(current [][]string, used map[string]bool) {
		path := findShortestPath(start, end, rooms, used)
		if path == nil {
			if len(current) > len(best) {
				best = copyPaths(current)
			}
			return
		}

		current = append(current, path)

		newUsed := copyUsed(used)
		for i := 1; i < len(path)-1; i++ {
			newUsed[path[i]] = true
		}

		dfs(current, newUsed)
	}

	dfs(nil, make(map[string]bool))
	return best
}

func copyUsed(src map[string]bool) map[string]bool {
	dst := make(map[string]bool)
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func copyPaths(paths [][]string) [][]string {
	out := make([][]string, len(paths))
	for i := range paths {
		out[i] = append([]string{}, paths[i]...)
	}
	return out
}
