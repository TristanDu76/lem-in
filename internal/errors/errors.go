package errors

import (
	"fmt"
	"lemIn/models"
	"os"
	"strings"
)

func ErrorCheck(ants []models.Ant, rooms []models.Room, links []models.Link, startedId string, endedId string, totalAnt int) {
	MinimalAnt(totalAnt)
	ValidRoomFormat(rooms)
	CheckDontHaveLink(rooms, links)
}

func MinimalAnt(totalAnt int) {
	if totalAnt <= 0 {
		fmt.Println("erreur nb fourmis")
		os.Exit(1)
	}
}

func ValidRoomFormat(rooms []models.Room) {

	UniqueRoomCheck(rooms)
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

func ValidCoordsFormat(numberArgs int) {
	if numberArgs != 3 {
		fmt.Println("mauvais format coords")
		os.Exit(1)
	}
}

func ValidNumberArgs(lineData string, mode string) {
	switch mode {
	case "rooms":

		data := strings.Split(lineData, " ")
		if len(data) != 3 {
			fmt.Println("pas assez d'args dans la room")
			os.Exit(1)
		}
	case "links":

		switch {
		case len(lineData) != 3:
			fmt.Println("trop ou pas assez d'args dans le link")
			os.Exit(1)
		case lineData[1] != '-':
			fmt.Println("mauvais format")
			os.Exit(1)
		}
	}
}

func ValidNumberStartEnd(datas []string) {
	var numStart int
	var numEnd int

	for i := 0; i < len(datas); i++ {
		lineData := datas[i]

		if strings.Contains(lineData, "##start") {
			numStart++
		}

		if strings.Contains(lineData, "##end") {
			numEnd++
		}
	}

	if numStart != 1 {
		fmt.Println("mauvais nb de start")
		os.Exit(1)
	}

	if numEnd != 1 {
		fmt.Println("mauvais nb de end")
		os.Exit(1)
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
