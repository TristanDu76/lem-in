package parser

import (
	"fmt"
	"lemIn/internal/input"
	"lemIn/models"
	"strconv"
	"strings"
)

func Parser() ([]models.Ant, []*models.Room, []models.Link, string, string, int) {
	datas := strings.Split(string(input.ReadFile()), "\n")

	var links []models.Link
	var ants []models.Ant
	var rooms []*models.Room // slice of pointers now ✅

	totalAnt, err := strconv.Atoi(datas[0])
	if err != nil {
		fmt.Println("erreur") // TODO: improve error handling
	}

	startedId, endedId := GetStartEndRoom(datas)
	GetAnts(totalAnt, startedId, &ants)
	GetRooms(datas, &rooms)
	GetLinks(datas, &rooms, &links)

	return ants, rooms, links, startedId, endedId, totalAnt
}

func BuildAdjency(links []models.Link) {
	for _, link := range links {
		link.Room1.Neighbors = append(link.Room1.Neighbors, link.Room2)
		link.Room2.Neighbors = append(link.Room2.Neighbors, link.Room1)
	}
}
