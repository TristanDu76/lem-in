package pathfinder

import (
	"fmt"
	"lemIn/models"
	"os"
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

func PathFinder(ants []*models.Ant, rooms []*models.Room, startedId string, endedId string) {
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

	for _, room := range rooms {
		if room.Name == startedName {
			startedRoom = room
			break
		}
	}

	queue := []*models.Room{startedRoom}
	parent := make(map[string]string)
	result := ""
	startedRoom.State = true

	for len(queue) > 0 {
		currentRoom := queue[0]
		queue = queue[1:]

		result += currentRoom.Name + " -> "

		if currentRoom.IsEnd {
			result = BuildShortestPath(parent, startedName, currentRoom.Name)
			fmt.Println(result)
			os.Exit(1)
		}

		for _, neighbor := range currentRoom.Neighbors {
			if !neighbor.State {
				neighbor.State = true
				parent[neighbor.Name] = currentRoom.Name
				queue = append(queue, neighbor)
			}
		}
	}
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

func BuildShortestPath(parent map[string]string, startedName string, endedName string) string {
	var path []string
	currentRoomName := endedName

	for currentRoomName != startedName {
		path = append([]string{currentRoomName}, path...)
		currentRoomName = parent[currentRoomName]
	}

	path = append([]string{startedName}, path...)

	result := ""
	for i, room := range path {
		result += room
		if i < len(path)-1 {
			result += " -> "
		}
	}

	return result
}
