package parser

import (
	"fmt"
	"lemIn/internal/input"
)

func Parser() {
	datas := string(input.ReadFile())

	fmt.Println(datas)
}
