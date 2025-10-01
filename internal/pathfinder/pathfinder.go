package pathfinder

import (
	"fmt"
	"lemIn/models"
	"os"
)

func PathFinder(ants []*models.Ant, rooms []*models.Room, links []models.Link, startedId string, endedId string) {
	//TO-DO: refaire au propre, temporaire
	startedName := ""
	endedName := ""
	for _, r := range startedId {
		if r == ' ' {
			break
		}
		startedName += string(r)
	}

	for _, r := range endedId {
		if r == ' ' {
			break
		}
		endedName += string(r)
	}

	FoundPath(rooms, startedName, endedName)
}

func BuildShortestPath(parent map[string]string, startedName string, endedName string) string {
	var path []string
	actualNode := endedName

	for actualNode != startedName {
		path = append([]string{actualNode}, path...)
		actualNode = parent[actualNode]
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

// Found a path to end room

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

func SetUpEndAndStart(rooms []*models.Room, startedId string, endedId string) {
	//TO-DO: refaire au propre, temporaire
	startedName := ""
	endedName := ""
	for _, r := range startedId {
		if r == ' ' {
			break
		}
		startedName += string(r)
	}

	for _, r := range endedId {
		if r == ' ' {
			break
		}
		endedName += string(r)
	}

	for _, room := range rooms {
		roomId := room.Name
		switch roomId {
		case startedName:
			room.IsStart = true
		case endedName:
			room.IsEnd = true
		}
	}
}
