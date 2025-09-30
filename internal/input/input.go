package input

import (
	"fmt"
	"lemIn/internal/errors"
	"lemIn/utils"
	"os"
)

// This function read a file on stock the result on table of byte.
//
// @return []byte 			: All datas on file
// @return error 			: Error message on utils package and Exit with error status code 1 (general error code)

func ReadFile() []byte {
	args := os.Args
	errors.ValidNumberArgsInput(args)

	fileName := args[1]

	input, err := os.ReadFile(utils.FilePath + fileName)
	if err != nil {
		fmt.Println(utils.ErrorReadFile, fileName, err)
		os.Exit(1)
	}

	return input
}
