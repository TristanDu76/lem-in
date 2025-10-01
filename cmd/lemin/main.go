package main

import (
	"fmt"
	"lemIn/internal/errors"
	"lemIn/internal/parser"
	"lemIn/internal/pathfinder"
)

func main() {
	ants, rooms, links, startedId, endedId, totalAnt := parser.Parser()

	parser.GetNeighbors(links)

	errors.ErrorCheck(ants, rooms, links, startedId, endedId, totalAnt)

	pathfinder.SetUpEndAndStart(rooms, startedId, endedId)

	for _, ant := range ants {
		fmt.Print("ANT: ")
		fmt.Println(ant)
	}

	for _, room := range rooms {
		fmt.Print("ROOM: ")
		fmt.Println(room)
	}

	for _, link := range links {
		fmt.Println("LINK: ")
		fmt.Print("- ROOM 1: ")
		fmt.Println(link.Room1)
		fmt.Print("- ROOM 2: ")
		fmt.Println(link.Room2)
	}

	fmt.Println("START ON: " + startedId)
	fmt.Println("END ON: " + endedId)

	pathfinder.PathFinder(ants, rooms, links, startedId, endedId)

	for _, ant := range ants {
		if ant.RoomName == "3" {
			fmt.Println(ant)
		}
	}
}
