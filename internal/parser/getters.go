package parser

import (
	"fmt"
	"lemIn/internal/errors"
	"lemIn/models"
	"os"
	"strconv"
	"strings"
)

//

func GetLinks(datas []string, rooms *[]models.Room, links *[]models.Link) {

	for i := 1; i < len(datas); i++ {
		lineData := datas[i]

		var roomName1 string
		var roomName2 string
		var constructName string
		var correctRooms []models.Room

		if strings.Contains(lineData, "-") {
			errors.ValidNumberArgs(lineData, "links")
			for _, rData := range lineData {
				if rData == '-' || rData == ' ' {
					if roomName1 == "" {
						roomName1 = constructName
						constructName = ""
						continue
					}
				}
				constructName += string(rData)
				continue
			}

			roomName2 = constructName
		} else {
			continue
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

		switch len(correctRooms) {
		case 2:
			link := models.Link{
				Room1: &correctRooms[0],
				Room2: &correctRooms[1],
			}

			*links = append(*links, link)
		default:
			if i != len(datas)-1 {
				os.Exit(1)
			}
		}
	}
}

// one end and one start id, if not, print error and os.exit

func GetStartEndRoom(datas []string) (string, string) {
	errors.ValidNumberStartEnd(datas)

	var startedId string
	var endedId string

	for i := 0; i < len(datas); i++ {
		switch {
		case datas[i] == "##start":
			if len(startedId) != 0 {
				//TO-DO: error
			}
			startedId = datas[i+1]
			continue
		case datas[i] == "##end":
			if len(endedId) != 0 {
				//TO-DO: error
			}
			endedId = datas[i+1]
			continue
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

		errors.ValidNumberArgs(lineData, "rooms")

		var nameRoom string
		var constructName string

		var roomCoordX int
		var roomCoordY int

		for i, rData := range lineData {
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
				errors.ValidCoordsFormat(len(lineData[i:]))
				if string(rData) == " " {
					continue
				}

				if string(rData) == "" {
					fmt.Println("empty")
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
