package models

type Room struct {
	Name      string
	X         int
	Y         int
	IsStart   bool
	IsEnd     bool
	State     bool
	Neighbors []*Room
}
