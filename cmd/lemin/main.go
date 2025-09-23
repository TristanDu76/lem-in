package main

import (
	"fmt"
	"lemIn/internal/parser"
)

func main() {
	ants, rooms, startedId, endedId := parser.Parser()

	for _, ant := range ants {
		fmt.Print("ANT: ")
		fmt.Println(ant)
	}

	for _, room := range rooms {
		fmt.Print("ROOM: ")
		fmt.Println(room)
	}

	fmt.Println("START ON: " + startedId)
	fmt.Println("END ON: " + endedId)
}
