package input

import (
	"fmt"
	"lemIn/utils"
	"os"
)

func ReadFile() []byte {
	// TODO: Check error number of args
	fileName := os.Args[1]

	input, err := os.ReadFile(utils.FilePath + fileName)
	if err != nil {
		// TODO: Error
		fmt.Println("erreur")
	}

	return input
}
