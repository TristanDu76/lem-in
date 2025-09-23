package models

type Room struct {
	Name    string
	x       int
	y       int
	isStart bool
	isEnd   bool
	State   bool
}
