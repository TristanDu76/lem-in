package errors

import (
	"fmt"
	"lemIn/models"
	"os"
)

func ErrorCheck(ants []models.Ant, rooms []models.Room, links []models.Link, startedId string, endedId string, totalAnt int) {
	MinimalAnt(totalAnt)
	UniqueRoomCheck(rooms)
	CheckDontHaveLink(rooms, links)
}

func MinimalAnt(totalAnt int) {
	if totalAnt <= 0 {
		fmt.Println("erreur nb fourmis")
		os.Exit(1)
	}
}

func UniqueRoomCheck(rooms []models.Room) {

	// Check if rooms has unique name
	seenName := make(map[string]bool)
	for _, room := range rooms {
		if seenName[room.Name] {
			fmt.Println("doublon name trouvé")
			os.Exit(1)
		}
		seenName[room.Name] = true
	}

	// Check if rooms has unique coords
	seenCoord := make(map[[2]int]bool)
	for _, room := range rooms {
		coord := [2]int{room.X, room.Y}
		if seenCoord[coord] {
			fmt.Println("doublon coords trouvé")
			os.Exit(1)
		}
		seenCoord[coord] = true
	}
}

func CheckDontHaveLink(rooms []models.Room, links []models.Link) {
	for _, room := range rooms {
		var linkFound bool
		for _, link := range links {
			if room == *link.Room1 || room == *link.Room2 {
				linkFound = true
			}
		}
		if !linkFound {
			fmt.Println("pas de link trouvé pour la room", room.Name)
			os.Exit(1)
		}
	}
}
