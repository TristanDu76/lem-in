package parser

import (
	"fmt"
	"lemIn/models"
	"strconv"
	"strings"
)

func GetLinks(datas []string, rooms *[]models.Room, links *[]models.Link) {

	for i := 1; i < len(datas); i++ {
		lineData := datas[i]

		var roomName1 string
		var roomName2 string
		var correctRooms []models.Room

		if strings.Contains(lineData, "-") {
			for _, rData := range lineData {
				if rData == '-' || rData == ' ' {
					continue
				}

				if roomName1 != "" {
					roomName2 = string(rData)
					continue
				}

				roomName1 = string(rData)
				continue
			}
		}

		for _, room := range *rooms {
			switch room.Name {
			case roomName1:
				correctRooms = append(correctRooms, room)
			case roomName2:
				correctRooms = append(correctRooms, room)
			default:
				continue
			}
		}

		if len(correctRooms) > 0 {
			link := models.Link{
				Room1: &correctRooms[0],
				Room2: &correctRooms[1],
			}

			*links = append(*links, link)
		}
	}
}

func GetStartEndRoom(datas []string) (string, string) {
	var startedId string
	var endedId string

	for i := 0; i < len(datas); i++ {
		switch datas[i] {
		case "##start":
			startedId = datas[i+1]
		case "##end":
			endedId = datas[i+1]
		default:
			// TO-DO: error
		}
	}

	return startedId, endedId
}

func GetAnts(totalAnt int, startedId string, ants *[]models.Ant) {
	for i := 1; i < totalAnt+1; i++ {
		ant := models.Ant{
			Id:       i,
			RoomName: startedId,
			Ended:    false,
			Started:  false,
		}
		*ants = append(*ants, ant)
	}
}

func GetRooms(datas []string, rooms *[]models.Room) {
	for i := 1; i < len(datas); i++ {
		lineData := datas[i]

		if strings.Contains(lineData, "##") {
			continue
		}

		if strings.Contains(lineData, "-") {
			continue
		}

		var nameRoom string
		var constructName string
		var roomCoordX int
		var roomCoordY int

		for _, rData := range lineData {
			if string(rData) == " " && nameRoom == "" {
				nameRoom = constructName
				constructName = ""
				continue
			}

			if nameRoom == "" {
				constructName += string(rData)
				continue
			}

			if nameRoom != "" && roomCoordX == 0 {
				if string(rData) == " " {
					continue
				}

				xNumber, err := strconv.Atoi(string(rData))
				if err != nil {
					// TO-DO: error
					fmt.Println("erreur")
				}

				roomCoordX = xNumber
				continue
			}

			if roomCoordX > 0 {
				if string(rData) == " " {
					continue
				}

				yNumber, err := strconv.Atoi(string(rData))
				if err != nil {
					// TO-DO: error
					fmt.Println("erreur")
				}

				roomCoordY = yNumber
				continue
			}
		}

		room := models.Room{
			Name:    nameRoom,
			X:       roomCoordX,
			Y:       roomCoordY,
			IsStart: false,
			IsEnd:   false,
			State:   false,
		}

		*rooms = append(*rooms, room)
	}
}
