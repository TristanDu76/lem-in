package simulator

import (
	"lemIn/internal/output"
	"lemIn/models"
)

// This function simulate ant movements and return movement of ants.
//
// @param [][]*models.Room 		: List of best paths (get by simulator.OptimalDistribution)
// @param []int				 	: Good distribution of ants for this paths
//
// @return [][]string			: All moves of ants when good format (L<ant id>-<next room id> (example: L50-EndedRoom))

func SimulateAntMovements(paths [][]*models.Room, distribution []int, totalAnt int) [][]string {
	var allMoves [][]string

	// Store the lengths of each path
	pathLengths := make([]int, len(paths))
	for i, path := range paths {
		pathLengths[i] = len(path) - 1
	}

	var ants []*models.Ant

	// Assign each ant to a path according to distribution
	antAssignments := make([]int, totalAnt)
	assignIdx := 0
	for {
		allDone := true
		for pathIdx := 0; pathIdx < len(paths); pathIdx++ {
			if distribution[pathIdx] > 0 {
				antAssignments[assignIdx] = pathIdx
				distribution[pathIdx]--
				assignIdx++
				allDone = false
				if assignIdx >= totalAnt {
					break
				}
			}
		}
		if allDone || assignIdx >= totalAnt {
			break
		}
	}

	// Restore distribution after assignments
	for pathIdx := 0; pathIdx < len(paths); pathIdx++ {
		distribution[pathIdx] = 0
	}
	for _, pathIdx := range antAssignments {
		distribution[pathIdx]++
	}

	// Create SimAnt structs in the assigned order
	for i := 0; i < totalAnt; i++ {
		ants = append(ants, &models.Ant{
			Id:      i + 1,
			PathIdx: antAssignments[i],
			Step:    0,
		})
	}

	finished := 0

	// Simulate movement until all ants have reached the end
	for finished < totalAnt {
		turnMoves := make(map[int]string)
		occupiedRooms := make(map[string]bool)
		sentFromStart := make(map[int]bool) // Track one ant per path per turn

		// Phase 1: Move ants already on paths (in reverse order)
		for i := len(ants) - 1; i >= 0; i-- {
			ant := ants[i]

			if ant.Step == 0 || ant.Step >= len(paths[ant.PathIdx])-1 {
				continue
			}

			nextStep := ant.Step + 1
			nextRoom := paths[ant.PathIdx][nextStep]

			canMove := false
			if nextRoom.IsEnd {
				canMove = true
			} else if !occupiedRooms[nextRoom.Name] {
				canMove = true
				occupiedRooms[nextRoom.Name] = true
			}

			if canMove {
				ant.Step = nextStep
				move := output.AssignFormatToMove(ant.Id, nextRoom.Name)
				turnMoves[ant.Id] = move

				if nextRoom.IsEnd {
					finished++
				}
			} else {
				currentRoom := paths[ant.PathIdx][ant.Step]
				if !currentRoom.IsStart && !currentRoom.IsEnd {
					occupiedRooms[currentRoom.Name] = true
				}
			}
		}

		// Phase 2: Send new ants from the start
		for i := 0; i < len(ants); i++ {
			ant := ants[i]

			if ant.Step == 0 {
				if sentFromStart[ant.PathIdx] {
					continue
				}

				nextStep := 1
				nextRoom := paths[ant.PathIdx][nextStep]

				canMove := false
				if nextRoom.IsEnd {
					canMove = true
				} else if !occupiedRooms[nextRoom.Name] {
					canMove = true
					occupiedRooms[nextRoom.Name] = true
				}

				if canMove {
					ant.Step = nextStep
					move := output.AssignFormatToMove(ant.Id, nextRoom.Name)
					turnMoves[ant.Id] = move
					sentFromStart[ant.PathIdx] = true

					if nextRoom.IsEnd {
						finished++
					}
				}
			}
		}

		// Collect moves in order of ant IDs
		if len(turnMoves) > 0 {
			var currentMoves []string
			for id := 1; id <= totalAnt; id++ {
				if move, exists := turnMoves[id]; exists {
					currentMoves = append(currentMoves, move)
				}
			}
			allMoves = append(allMoves, currentMoves)
		}
	}

	return allMoves
}
