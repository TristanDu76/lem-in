package pathfinder

import (
	"fmt"
	"lemIn/models"
)

// This function call goods functions for get correct path.
//
// @param []*models.Ant			: Table of all ants
// @param []*models.Room		: Table of all rooms
// @param string				: Start room ID (and coords)
// @param string				: End room ID (and coords)
//
// This function call multiple function.
// SetUpEndStart to get name of started and ended room.
// FoundPath to get a correct path to ended room.

func PathFinder(rooms []*models.Room, startedId string, endedId string) {
	startedName, endedName := SetUpEndAndStart(rooms, startedId, endedId)
	FoundPath(rooms, startedName, endedName)
}

// This function get a correct path and call another function for get optimized path.
//
// @param []*models.Room		: Table of all rooms
// @param string				: Start room name
// @param string				: End room name
// @return print				: Print result of shortest path
//
// Initialized a queue var with all rooms required to be explored (on start, initialized with just startedRoom).
// Initialize parent map to track where each room was reached from.
// If ended room find on currentRoom, call BuildShortestPath with parent and get the optimized path.
// Else if mark State key on true to signified have been added to queue for exploration on this room.

func FoundPath(rooms []*models.Room, startedName string, endedName string) {
	var startedRoom *models.Room
	paths := make(map[int][]*models.Room)
	idPath := 0
	usedRooms := make(map[string]bool)

	for _, room := range rooms {
		if room.Name == startedName {
			startedRoom = room
			break
		}
	}

	for {
		ResetUnusedRoom(&rooms)
		queue := []*models.Room{startedRoom}

		previousPathCount := len(paths)

		FindAllPaths(rooms, paths, startedRoom, startedName, &idPath, queue, usedRooms)

		if len(paths) == previousPathCount {
			break
		}

		lastPath := paths[idPath-1]
		for _, room := range lastPath {
			if room.Name != startedName && !room.IsEnd {
				usedRooms[room.Name] = true
			}
		}
	}

	fmt.Println("Tous les chemins trouvés:", paths)
}

// This function get a optimized path.
//
// @param map[string]string		: Map to track where each room was reached from.
// @param string				: Start room name
// @param string				: End room name
// @return string				: Result formatted of the shortest path.
//
// Initialize the final path and add the most optimized path from started room to ended room.
// Prepend each room to the path to maintain correct order (start to end).
// Move to the parent room (where the current room was reached from).
// And finally add the started room name at the start of path.

func BuildShortestPath(parent map[string]*models.Room, startedRoom *models.Room, endRoom *models.Room) []*models.Room {
	var path []*models.Room
	currentRoom := endRoom

	for currentRoom != startedRoom {
		path = append([]*models.Room{currentRoom}, path...)
		currentRoom = parent[currentRoom.Name]
	}

	path = append([]*models.Room{startedRoom}, path...)
	return path
}

func ResetUnusedRoom(rooms *[]*models.Room) {
	for _, room := range *rooms {
		room.State = false
	}
}

func FindAllPaths(rooms []*models.Room, paths map[int][]*models.Room, startedRoom *models.Room, startedName string, idPath *int, queue []*models.Room, usedRooms map[string]bool) {

	parent := make(map[string]*models.Room)
	startedRoom.State = true

	for len(queue) > 0 {
		currentRoom := queue[0]
		queue = queue[1:]

		if currentRoom.IsEnd {
			paths[*idPath] = BuildShortestPath(parent, startedRoom, currentRoom)
			*idPath++
			return
		}

		for _, neighbor := range currentRoom.Neighbors {
			if usedRooms[neighbor.Name] && !neighbor.IsEnd {
				continue
			}

			if !neighbor.State {
				neighbor.State = true
				parent[neighbor.Name] = currentRoom
				queue = append(queue, neighbor)
			}
		}
	}
}
