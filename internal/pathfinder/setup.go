package pathfinder

import (
	"lemIn/models"
)

// This function get name of started and ended room.
//
// @param []*models.Room		: Table of all rooms
// @param string				: Start room ID (and coords)
// @param string				: End room ID (and coords)
// @return *models.Room			: Start room name
// @return *models.Room			: End room name

func SetUpEndAndStart(rooms []*models.Room, startedId string, endedId string) (*models.Room, *models.Room) {
	var startedRoom *models.Room
	var endedRoom *models.Room

	for _, room := range rooms {
		roomId := room.Name
		switch roomId {
		case startedId:
			room.IsStart = true
			startedRoom = room
		case endedId:
			room.IsEnd = true
			endedRoom = room
		}
	}

	return startedRoom, endedRoom
}
