package input

import (
	"fmt"
	"lemIn/internal/errors"
	"lemIn/utils"
	"os"
	"strings"
)

// This function read a file on stock the result on table of byte.
//
// @return []byte 			: All datas on file
// @return error 			: Error message on utils package and Exit with error status code 1 (general error code)

func ReadFile() []byte {
	args := os.Args
	errors.ValidNumberArgsInput(args)

	fileName := args[1]

	if !strings.Contains(fileName, "assets/") {
		fileName = utils.FilePath + fileName
	}

	input, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Println(utils.ErrorReadFile, fileName, err)
		os.Exit(1)
	}

	return input
}
