package errors

import (
	"fmt"
	"lemIn/utils"
	"os"
	"strings"
)

func ValidCoordsFormat(numberArgs int) {
	if numberArgs != 3 {
		fmt.Printf(utils.ErrorCoordsFormat)
		os.Exit(1)
	}
}

func ValidNumberArgs(lineData string, mode string) {
	switch mode {
	case "rooms":

		data := strings.Split(lineData, utils.SeparatorRoomKey)
		if len(data) != 3 {
			fmt.Printf(utils.ErrorCoordsFormat, data[0])
			os.Exit(1)
		}
	case "links":

		switch {
		case len(lineData) != 3:
			fmt.Printf(utils.ErrorNotCorrectNumberArgLinks)
			os.Exit(1)
		case string(lineData[1]) != utils.SeparatorLinkKey:
			fmt.Printf(utils.ErrorNotCorrectNumberArgLinks)
			os.Exit(1)
		}
	}
}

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
