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

		// Trouver les salles dans l'ordre correct
		var room1 *models.Room
		var room2 *models.Room

		for _, room := range *rooms {
			if room.Name == roomName1 {
				room1 = room
			}
			if room.Name == roomName2 {
				room2 = room
			}
		}

		// Créer le lien seulement si les deux salles existent
		if room1 != nil && room2 != nil {
			link := models.Link{
				Room1: room1,
				Room2: room2,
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

	var startedId []string
	var endedId []string

	var startedIdStr string
	var endedIdStr string

	for i := 0; i < len(datas); i++ {
		switch {
		case datas[i] == utils.StartKey:
			startedId = strings.Split(datas[i+1], " ")
			startedIdStr = startedId[0]
			continue
		case datas[i] == utils.EndKey:
			endedId = strings.Split(datas[i+1], " ")
			endedIdStr = endedId[0]
			continue
		}
	}

	return startedIdStr, endedIdStr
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

		parts := strings.Fields(lineData)

		if len(parts) != 3 {
			fmt.Printf(utils.ErrorCoordsFormat, lineData)
			os.Exit(1)
		}

		nameRoom := parts[0]

		roomCoordX, err := strconv.Atoi(parts[1])
		if err != nil {
			fmt.Printf(utils.ErrorVarConvert, parts[1], err)
			os.Exit(1)
		}

		roomCoordY, err := strconv.Atoi(parts[2])
		if err != nil {
			fmt.Printf(utils.ErrorVarConvert, parts[2], err)
			os.Exit(1)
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
// @param []models.Link 		: List of all ants (filled by this function)
//
// @fill []models.Link 			: Fill the "Neighbors" table with all room linked with this room.

func GetNeighbors(links []models.Link) {
	for _, link := range links {
		link.Room1.Neighbors = append(link.Room1.Neighbors, link.Room2)
		link.Room2.Neighbors = append(link.Room2.Neighbors, link.Room1)
	}
}

// This functions get disjoints paths.
//
// @param [][]*models.Room 		: List of all paths possibles
//
// @return [][][]*models.Room 	: Return all disjoints paths possibles

func GetDisjointPaths(allPaths [][]*models.Room) [][][]*models.Room {
	var disjointSets [][][]*models.Room
	currentSet := []int{}
	var usedRooms map[string]bool
	startIndex := 0
	GenerateDisjointSets(allPaths, &disjointSets, currentSet, usedRooms, startIndex)
	return disjointSets
}

// This functions used backtracking and dfs algorythms.
// Take all paths and fill var of disjoints paths.
//
// @param [][]*models.Room 		: List of all paths possibles
// @param *[][][]*models.Room 	: List of all disjoints paths possibles
// @param []int					: Current path indexes used in the disjoint set
// @param map[string]bool		: List of current used rooms on all disjoints paths
// @param startIdx 				: Starting index in allPaths to begin searching from
//
// @fill [][][]*models.Room 	: Filled all disjoints paths possibles

func GenerateDisjointSets(allPaths [][]*models.Room, disjointSets *[][][]*models.Room, currentSet []int, usedRooms map[string]bool, startIdx int) {

	// Fill disjoints paths list
	if len(currentSet) > 0 {
		set := make([][]*models.Room, len(currentSet))
		for i, idx := range currentSet {
			set[i] = allPaths[idx]
		}
		*disjointSets = append(*disjointSets, set)
	}

	for pathIdx := startIdx; pathIdx < len(allPaths); pathIdx++ {

		// If a room on this path is already added in disjoints paths list
		isDisjoint := true
		for roomIdx := 1; roomIdx < len(allPaths[pathIdx])-1; roomIdx++ {
			roomName := allPaths[pathIdx][roomIdx].Name
			if usedRooms[roomName] {
				isDisjoint = false
				break
			}
		}

		// if find disjoint path
		if isDisjoint {

			// Copy the old list of used rooms
			newUsedRooms := make(map[string]bool)
			for roomName := range usedRooms {
				newUsedRooms[roomName] = true
			}

			// Add new rooms used on this call
			for roomIdx := 1; roomIdx < len(allPaths[pathIdx])-1; roomIdx++ {
				roomName := allPaths[pathIdx][roomIdx].Name
				newUsedRooms[roomName] = true
			}

			// Add the path
			newSet := append(currentSet, pathIdx)

			// Backtracking to continue search all disjoints paths
			GenerateDisjointSets(allPaths, disjointSets, newSet, newUsedRooms, pathIdx+1)
		}
	}
}
