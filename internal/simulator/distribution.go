package simulator

import (
	"lemIn/internal/parser"
	"lemIn/models"
)

// This functions calc must optimal distribution of ants
//
// @param int					: List of all paths possibles
// @param [][]*models.Room	 	: List of all disjoints paths possibles
//
// @return [][]*models.Room 	: Filled all disjoints paths possibles
// @return []int				: All turns

func OptimalDistribution(totalAnt int, allPaths [][]*models.Room) ([][]*models.Room, []int) {

	// If have unique path, use them
	if len(allPaths) == 1 {
		return allPaths, []int{totalAnt}
	}

	disjointSets := parser.GetDisjointPaths(allPaths)

	var bestPaths [][]*models.Room
	var bestDistribution []int

	minTurns := int(^uint(0) >> 1) // Max int

	for _, pathSet := range disjointSets {

		distribution := DistributeAnts(totalAnt, pathSet)
		turns := CalculateTurns(pathSet, distribution)

		// Calculate the length of current path
		totalLength := 0
		for _, path := range pathSet {
			totalLength += len(path) - 1
		}

		// Calculate the length of bestPaths for compare this length of current path
		bestTotalLength := 0
		for _, path := range bestPaths {
			bestTotalLength += len(path) - 1
		}

		shouldUpdate := false

		// If have less turns of minTurns (turn founded on precedent paths)
		if turns < minTurns {
			shouldUpdate = true
		} else if turns == minTurns {
			// If turns are equal, prefer the set with more paths
			if len(pathSet) > len(bestPaths) {
				shouldUpdate = true
			} else if len(pathSet) == len(bestPaths) && totalLength < bestTotalLength {
				// If number of paths is equal, prefer the set with smaller total length
				shouldUpdate = true
			}
		}

		// Update the best set if a better distribution is found
		if shouldUpdate {
			minTurns = turns
			bestPaths = pathSet
			bestDistribution = distribution
		}
	}

	return bestPaths, bestDistribution
}

// Distribute ants on pahtSet from disjointsPaths.
//
// @param int					: Number of total ants
// @param [][]*models.Room	 	: List of current disjoints paths checked
//
// @return []int				: Number of ants deploy for each path

func DistributeAnts(totalAnt int, paths [][]*models.Room) []int {

	pathLengths := make([]int, len(paths))
	for i, path := range paths {
		pathLengths[i] = len(path) - 1
	}

	distribution := make([]int, len(paths))

	// For each ant, choose the best path
	for ant := 0; ant < totalAnt; ant++ {
		bestPathIdx := 0
		minFinishTime := pathLengths[0] + distribution[0]

		for i := 1; i < len(paths); i++ {

			// Path length plus the number of ants already assigned to it
			// Because each additional ant adds a delay to the path
			finishTime := pathLengths[i] + distribution[i]

			// If the new "length" is better of precedent length
			if finishTime < minFinishTime {
				minFinishTime = finishTime
				bestPathIdx = i
			}
		}

		// Assign this ant to the chosen path
		distribution[bestPathIdx]++
	}

	return distribution
}

// Calculate turns with a certain distribution of ants.
//
// @param [][]*models.Room		: List of current disjoint path checked
// @param []int   				: Number of ants distributed on each path
//
// @return int					: Number of turns for this disjoint path with this distribution

func CalculateTurns(paths [][]*models.Room, distribution []int) int {
	maxTurns := 0

	for i, path := range paths {
		if distribution[i] > 0 {
			turns := len(path) - 1 + distribution[i] - 1
			if turns > maxTurns {
				maxTurns = turns
			}
		}
	}

	return maxTurns
}
