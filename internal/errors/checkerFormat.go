package errors

import (
	"fmt"
	"lemIn/utils"
	"os"
	"strings"
)

// This function check if have good format for rooms [<CoordX><Space><CoordY>].
//
// @param int 				: Number of args founded per line (get on data.txt (on GetRooms and GetLinks functions))
// @return error 			: Error message on utils package and Exit with error status code 1 (general error code)

func ValidCoordsFormat(numberArgs int) {
	if numberArgs != 3 {
		fmt.Printf(utils.ErrorCoordsFormat)
		os.Exit(1)
	}
}

// This function check if have good format for rooms and links (room: [<ID><Space><CoordX><CoordY>] | link: [<ID1><-><ID2>]).
//
// @param string 			: This string contain a line from data.txt (this string provided from GetRooms and GetLinks)
// @return error 			: Error message on utils package and Exit with error status code 1 (general error code)

func ValidNumberArgs(lineData string, mode string) {
	switch mode {
	case "rooms":

		data := strings.Split(lineData, utils.SeparatorRoomKey)
		if len(data) != 3 {
			fmt.Printf(utils.ErrorCoordsFormat, data[0])
			os.Exit(1)
		}
	case "links":
		parts := strings.Split(lineData, utils.SeparatorLinkKey)

		if len(parts) != 2 {
			fmt.Printf(utils.ErrorNotCorrectNumberArgLinks)
			os.Exit(1)
		}

		if parts[0] == "" || parts[1] == "" {
			fmt.Printf(utils.ErrorNotCorrectNumberArgLinks)
			os.Exit(1)
		}
	}
}

// This function check if have good number of startkey and endkey.
//
// @param string 			: This string contain all datas
// @return error 			: Error message on utils package and Exit with error status code 1 (general error code)
//
// Range all line of data.txt (get from GetStartEndRoom) and count number of startkey and endkey.
// If zero or more than one start/end key is found, return an error.

func ValidNumberStartEnd(datas []string) {
	var numStart int
	var numEnd int

	for i := 0; i < len(datas); i++ {
		lineData := datas[i]

		if strings.Contains(lineData, utils.StartKey) {
			numStart++
		}

		if strings.Contains(lineData, utils.EndKey) {
			numEnd++
		}
	}

	if numStart != 1 {
		fmt.Printf(utils.ErrorNumberStartKey, numStart)
		os.Exit(1)
	}

	if numEnd != 1 {
		fmt.Printf(utils.ErrorNumberEndKey, numEnd)
		os.Exit(1)
	}
}

// This function check if have good number of args in launch command on the terminal.
//
// @param []string 			: This string contain command executed (with os.Args on ReadFile function)
// @return error 			: Error message on utils package and Exit with error status code 1 (general error code)
//
// If have not enough or too many args, return error.

func ValidNumberArgsInput(args []string) {
	if len(args) <= 1 || len(args) >= 4 {
		fmt.Printf(utils.ErrorNotCorrectNumberArgInput)
		os.Exit(1)
	}
}
