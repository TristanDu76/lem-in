package parser

import (
	"fmt"
	"lemIn/internal/errors"
	"lemIn/models"
	"lemIn/utils"
	"os"
	"strconv"
	"strings"
)

// This function get links from data file.
//
// @param []string 			: List of all datas from function Parser
// @param *[]*models.Room 	: List of all rooms getted per GetRooms
// @param *[]models.Link	: List of all links getted per GetLinks
//
// @fill *[]models.Link 	: All links getted on data file with format (<ID Room1><-><ID Room2>)

func GetLinks(datas []string, rooms *[]*models.Room, links *[]models.Link) {
	for i := 1; i < len(datas); i++ {
		lineData := datas[i]

		var roomName1 string
		var roomName2 string
		var constructName string
		var correctRooms []*models.Room

		if strings.Contains(lineData, utils.SeparatorLinkKey) {
			errors.ValidNumberArgs(lineData, "links")
			for _, rData := range lineData {
				if string(rData) == utils.SeparatorLinkKey || string(rData) == utils.SeparatorRoomKey {
					if roomName1 == "" {
						roomName1 = constructName
						constructName = ""
						continue
					}
				}
				constructName += string(rData)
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
			}
		}

		if len(correctRooms) == 2 {
			link := models.Link{
				Room1: correctRooms[0],
				Room2: correctRooms[1],
			}
			*links = append(*links, link)
		}
	}
}

// This function get position of start and end rooms.
//
// @param []string 			: List of all datas from function Parser
//
// @return string 			: Name and coords of starting room
// @return string 			: Name and coords of ending room

func GetStartEndRoom(datas []string) (string, string) {
	errors.ValidNumberStartEnd(datas)

	var startedId string
	var endedId string

	for i := 0; i < len(datas); i++ {
		switch {
		case datas[i] == utils.StartKey:
			startedId = datas[i+1]
			continue
		case datas[i] == utils.EndKey:
			endedId = datas[i+1]
			continue
		}
	}

	return startedId, endedId
}

// This functions create all ants.
//
// @param int 				: Number of ants required
// @param string 			: ID of started room (for set default position of any ants)
// @param *[]models.Ant 	: List of all ants (filled by this function)
//
// @fill *[]models.Ant 		: Create all ants with total number of ants from data file
// @return string 			: Name and coords of ending room

func GetAnts(totalAnt int, startedId string, ants *[]*models.Ant) {
	for i := 1; i < totalAnt+1; i++ {
		ant := models.Ant{
			Id:       i,
			RoomName: startedId,
			Ended:    false,
			Started:  false,
		}
		*ants = append(*ants, &ant)
	}
}

// This functions get all rooms.
//
// @param []string 			: List of all datas from function Parser
// @param *[]*models.Room 	: List of all ants (filled by this function)
//
// @fill *[]models.Room 	: All rooms getted on data file with format (<ID><Space><CoordX><CoordY>)
// @return string 			: Name and coords of ending room

func GetRooms(datas []string, rooms *[]*models.Room) {
	for i := 1; i < len(datas); i++ {
		lineData := datas[i]

		if strings.Contains(lineData, utils.PrefixCommentsKey) || strings.Contains(lineData, utils.SeparatorLinkKey) {
			continue
		}

		errors.ValidNumberArgs(lineData, "rooms")

		var nameRoom string
		var constructName string
		var roomCoordX int
		var roomCoordY int

		for i, rData := range lineData {
			if string(rData) == utils.SeparatorRoomKey && nameRoom == "" {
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

				xNumber, err := strconv.Atoi(string(rData))
				if err != nil {
					fmt.Printf(utils.ErrorVarConvert, xNumber, err)
					os.Exit(1)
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
					fmt.Printf(utils.ErrorVarConvert, yNumber, err)
					os.Exit(1)
				}
				roomCoordY = yNumber
			}
		}

		room := &models.Room{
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

// This functions get all links.
//
// @param []models.Link 	: List of all ants (filled by this function)
//
// @fill []models.Link 	: Fill the "Neighbors" table with all room linked with this room.

func GetNeighbors(links []models.Link) {
	for _, link := range links {
		link.Room1.Neighbors = append(link.Room1.Neighbors, link.Room2)
		link.Room2.Neighbors = append(link.Room2.Neighbors, link.Room1)
	}
}
