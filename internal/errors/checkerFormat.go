package errors

import (
	"fmt"
	"os"
	"strings"
)

func ValidCoordsFormat(numberArgs int) {
	if numberArgs != 3 {
		fmt.Println("mauvais format coords")
		os.Exit(1)
	}
}

func ValidNumberArgs(lineData string, mode string) {
	switch mode {
	case "rooms":

		data := strings.Split(lineData, " ")
		if len(data) != 3 {
			fmt.Println("pas assez d'args dans la room")
			os.Exit(1)
		}
	case "links":

		switch {
		case len(lineData) != 3:
			fmt.Println("trop ou pas assez d'args dans le link")
			os.Exit(1)
		case lineData[1] != '-':
			fmt.Println("mauvais format")
			os.Exit(1)
		}
	}
}

func ValidNumberStartEnd(datas []string) {
	var numStart int
	var numEnd int

	for i := 0; i < len(datas); i++ {
		lineData := datas[i]

		if strings.Contains(lineData, "##start") {
			numStart++
		}

		if strings.Contains(lineData, "##end") {
			numEnd++
		}
	}

	if numStart != 1 {
		fmt.Println("mauvais nb de start")
		os.Exit(1)
	}

	if numEnd != 1 {
		fmt.Println("mauvais nb de end")
		os.Exit(1)
	}
}
