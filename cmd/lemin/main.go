package main

import (
	"lemIn/internal/errors"
	"lemIn/internal/output"
	"lemIn/internal/parser"
	"lemIn/internal/pathfinder"
	"lemIn/internal/simulator"
	"lemIn/internal/visualizer"
	"os"
)

func main() {
	// Parsing datas
	ants, rooms, links, startedId, endedId, totalAnt := parser.Parser()

	// Get All neighbors
	parser.GetNeighbors(links)

	// Check if i have error
	errors.ErrorCheck(ants, rooms, links, startedId, endedId, totalAnt)

	// Get start and end room
	startedRoom, endedRoom := pathfinder.SetUpEndAndStart(rooms, startedId, endedId)

	// Find all paths
	allPaths := pathfinder.FindAllPaths(rooms, startedRoom, endedRoom)

	// Find bests paths with good distribution
	bestPaths, distribution := simulator.OptimalDistribution(totalAnt, allPaths)

	// Simulate and print moves
	moves := simulator.SimulateAntMovements(bestPaths, distribution, totalAnt)
	output.PrintMoves(moves, endedRoom)

	if len(os.Args) > 2 && os.Args[2] == "visualizer" {
		// Launch visualizer
		visualizer.StartVisualization(rooms, links, moves, totalAnt, startedRoom, endedRoom)
	}
}
