package pathfinder

import (
	"lemIn/models"
	"sort"
)

// This functions find all paths possibles
//
// @param []*models.Room 		: List of all rooms
// @param *models.Room		 	: Started room
// @param *models.Room			: Ended room
//
// @return [][]*models.Room 	: List of all paths possibles

func FindAllPaths(rooms []*models.Room, startedRoom *models.Room, endedRoom *models.Room) [][]*models.Room {

	var allPaths [][]*models.Room
	visited := make(map[string]bool)
	currentPath := []*models.Room{startedRoom}

	dfs(startedRoom, endedRoom, visited, currentPath, &allPaths)

	sortPaths(allPaths)

	return allPaths
}

// This functions sort paths per length
//
// @param [][]*models.Room 		: List of all paths
//
// @sort [][]*models.Room 		: Sort var of all paths

func sortPaths(paths [][]*models.Room) {
	// func(i, j int) bool returns true if element i should come before element j.
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})
}

// This functions search all paths and fill allPaths.
//
// @param *models.Room 			: current room checked
// @param *models.Room		 	: Ended room
// @param map[string]bool		: All rooms are visited
// @param []*models.Room		: Current path constructed with this dfs function
// @param *[][]*models.Room		: All paths founded
//
// @fill *[][]*models.Room 		: Filled allPaths function with paths founded

func dfs(current *models.Room, end *models.Room, visited map[string]bool, path []*models.Room, allPaths *[][]*models.Room) {

	// If current checked is end room, save the path
	if current == end {
		pathCopy := make([]*models.Room, len(path))
		copy(pathCopy, path)
		*allPaths = append(*allPaths, pathCopy)
		return
	}

	visited[current.Name] = true

	// Explore neighbors of current room
	for _, neighbor := range current.Neighbors {

		// If neighbors is not visited and is not start or end room
		if (!visited[neighbor.Name] && !neighbor.IsStart) || neighbor.IsEnd {

			// Add this room on path
			newPath := append(path, neighbor)
			dfs(neighbor, end, visited, newPath, allPaths)
		}
	}

	// If is visited or haven't found a ended room with this path, mark this room to unvisited
	if !current.IsStart {
		visited[current.Name] = false
	}

}
