package pathfinder

import "lemIn/models"

// This function get name of started and ended room.
//
// @param []*models.Room		: Table of all rooms
// @param string				: Start room ID (and coords)
// @param string				: End room ID (and coords)
// @return string				: Start room name
// @return string				: End room name

func SetUpEndAndStart(rooms []*models.Room, startedId string, endedId string) (string, string) {
	var startedName string
	var endedName string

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

	return startedName, endedName
}
