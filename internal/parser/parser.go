package parser

import (
	"fmt"
	"lemIn/internal/input"
	"lemIn/models"
	"strconv"
	"strings"
)

func Parser() ([]models.Ant, []models.Room, []models.Link, string, string, int) {
	datas := strings.Split(string(input.ReadFile()), "\n")

	var links []models.Link
	var ants []models.Ant
	var rooms []models.Room

	totalAnt, err := strconv.Atoi(datas[0])
	if err != nil {
		// TO-DO: Error
		fmt.Println("erreur")
	}

	startedId, endedId := GetStartEndRoom(datas)
	GetAnts(totalAnt, startedId, &ants)
	GetRooms(datas, &rooms)
	GetLinks(datas, &rooms, &links)

	return ants, rooms, links, startedId, endedId, totalAnt
}
