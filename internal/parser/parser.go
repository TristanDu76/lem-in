package parser

import (
	"fmt"
	"lemIn/internal/input"
	"lemIn/models"
	"strconv"
	"strings"
)

func Parser() ([]models.Ant, []models.Room, []models.Link, string, string) {
	datas := strings.Split(string(input.ReadFile()), "\n")

	var ants []models.Ant
	var rooms []models.Room
	var links []models.Link

	totalAnt, err := strconv.Atoi(datas[0])
	if err != nil {
		// TO-DO: Error
		fmt.Println("erreur")
	}

	var startedId string
	var endedId string

	// GET START AND END ROOM
	for i := 0; i < len(datas); i++ {
		if datas[i] == "##start" {
			startedId = datas[i+1]
		}
		if datas[i] == "##end" {
			endedId = datas[i+1]
		}
	}

	// GET ALL ROOMS DATA
	for i := 1; i < len(datas); i++ {
		lineData := datas[i]

		if strings.Contains(lineData, "##") {
			continue
		}

		if strings.Contains(lineData, "-") {
			continue
		}

		var nameRoom string
		var temp string
		var x int
		var y int

		for _, rData := range lineData {
			if string(rData) == " " && nameRoom == "" {
				nameRoom = temp
				temp = ""
				continue
			}

			if nameRoom == "" {
				temp += string(rData)
				continue
			}

			if nameRoom != "" && x == 0 {
				if string(rData) == " " {
					continue
				}
				xNumber, err := strconv.Atoi(string(rData))
				if err != nil {
					// TO-DO: error
					fmt.Println("erreur")
				}
				x = xNumber
				continue
			}

			if x > 0 {
				if string(rData) == " " {
					continue
				}
				yNumber, err := strconv.Atoi(string(rData))
				if err != nil {
					// TO-DO: error
					fmt.Println("erreur")
				}
				y = yNumber
				continue
			}
		}

		room := models.Room{
			Name:    nameRoom,
			X:       x,
			Y:       y,
			IsStart: false,
			IsEnd:   false,
			State:   false,
		}

		rooms = append(rooms, room)
	}

	// GET ALL ANTS
	for i := 1; i < totalAnt+1; i++ {
		ant := models.Ant{
			Id:       i,
			RoomName: startedId,
			Ended:    false,
			Started:  false,
		}
		ants = append(ants, ant)
	}

	SearchRoom(datas, rooms, &links)

	return ants, rooms, links, startedId, endedId
}

func SearchRoom(datas []string, rooms []models.Room, links *[]models.Link) {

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

		for _, room := range rooms {
			if room.Name == roomName1 {
				correctRooms = append(correctRooms, room)
			} else if room.Name == roomName2 {
				correctRooms = append(correctRooms, room)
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
