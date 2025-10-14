package output

import (
	"fmt"
	"lemIn/models"
	"lemIn/utils"
)

// PrintMoves prints all ant movements turn by turn in a clean format
func PrintMoves(moves [][]string, endRoom *models.Room) {
	fmt.Println()
	for turnIdx, turnMoves := range moves {
		fmt.Printf(utils.CurrentTurn, turnIdx+1) // Show turn number

		for _, move := range turnMoves {
			antId, roomName := ParseMove(move)
			if roomName == endRoom.Name {
				fmt.Printf(utils.FinalAntMove, antId, roomName)
			} else {
				fmt.Printf(utils.AntMove, antId, roomName)
			}
		}
		fmt.Printf(utils.SeparatorOutputValues)
		fmt.Println()
	}
}

// AssignFormatToMove formats a single move in a readable way
func AssignFormatToMove(antId int, roomName string) string {
	return fmt.Sprintf("L%d-%s", antId, roomName)
}

// ParseMove splits a move string like "L3-RoomA" into ant ID and room name
func ParseMove(move string) (int, string) {
	var antId int
	var roomName string
	fmt.Sscanf(move, "L%d-%s", &antId, &roomName)
	return antId, roomName
}
