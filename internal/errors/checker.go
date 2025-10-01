package errors

import (
	"fmt"
	"lemIn/models"
	"lemIn/utils"
	"os"
)

// This function check multiple errors.
//
// @param []models.Ant 		: All unique ants
// @param []*models.Room 	: All rooms get by GetRooms function
// @param []models.Link 	: All links get by GetLinks function
// @param string 			: This case, is started ID of ant started
// @param string      		: This case, is ended ID of ant ended
// @param int               : Total number of ants
//
// This function call anothers errors checks.
// MinimalAnt verifies if have been good number of ant for start.
// UniqueRoomCheck verifies if there is no unique room.
// CheckDontHaveLink verifies if a room haven't link with another room.

func ErrorCheck(ants []*models.Ant, rooms []*models.Room, links []models.Link, startedId string, endedId string, totalAnt int) {
	MinimalAnt(totalAnt)
	UniqueRoomCheck(rooms)
	CheckDontHaveLink(rooms, links)
}

// This function check if have a minimal ant required for start.
//
// @param int 				: Total of ants (get by GetAnts function)
// @return error			: Error message on utils package and Exit with error status code 1 (general error code)

func MinimalAnt(totalAnt int) {
	if totalAnt < utils.MinQuantityAntToStart {
		fmt.Printf(utils.ErrorNumberAnt)
		os.Exit(1)
	}
}

// This function check if all rooms are unique.
//
// @param []*models.Room 	: All rooms get by GetRooms function
// @return error			: Error message on utils package and Exit with error status code 1 (general error code)
//
// This function compare all room names with map.
// Also compare coordinates with same principle.

func UniqueRoomCheck(rooms []*models.Room) {
	// Check if rooms have unique names
	seenName := make(map[string]bool)
	for _, room := range rooms {
		if seenName[room.Name] {
			fmt.Printf(utils.ErrorNotUniqueRoomName, room.Name)
			os.Exit(1)
		}
		seenName[room.Name] = true
	}

	// Check if rooms have unique coordinates
	seenCoord := make(map[[2]int]bool)
	for _, room := range rooms {
		coord := [2]int{room.X, room.Y}
		if seenCoord[coord] {
			fmt.Printf(utils.ErrorNotUniqueRoomCoords, room.Name)
			os.Exit(1)
		}
		seenCoord[coord] = true
	}
}

// This function check if all rooms have a link.
//
// @param []*models.Room 	: All rooms get by GetRooms function
// @param []models.Link 	: All links get by GetLinks function
// @return error			: Error message on utils package and Exit with error status code 1 (general error code)
//
// This function compare all room and check if have a link.

func CheckDontHaveLink(rooms []*models.Room, links []models.Link) {
	for _, room := range rooms {
		linkFound := false
		for _, link := range links {
			if room == link.Room1 || room == link.Room2 {
				linkFound = true
				break
			}
		}
		if !linkFound {
			fmt.Printf(utils.ErrorNotLinkForThisRoom, room.Name)
			os.Exit(1)
		}
	}
}
