package errors

import (
	"fmt"
	"lemIn/models"
	"lemIn/utils"
	"os"
)

func ErrorCheck(ants []models.Ant, rooms []*models.Room, links []models.Link, startedId string, endedId string, totalAnt int) {
	MinimalAnt(totalAnt)
	UniqueRoomCheck(rooms)
	CheckDontHaveLink(rooms, links)
}

func MinimalAnt(totalAnt int) {
	if totalAnt < utils.MinQuantityAntToStart {
		fmt.Printf(utils.ErrorNumberAnt)
		os.Exit(1)
	}
}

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

func CheckDontHaveLink(rooms []*models.Room, links []models.Link) {
	for _, room := range rooms {
		linkFound := false
		for _, link := range links {
			// Compare by pointer directly (or Name if you prefer)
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
