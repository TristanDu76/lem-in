package input

import (
	"fmt"
	"os"
)

func ReadFile() []byte {
	// TO-DO: Check error number of args
	fileName := os.Args[1]

	input, err := os.ReadFile(fileName)
	if err != nil {
		// TO-DO: Error
		fmt.Println("erreur")
	}

	return input
}
