package p1

import (
	"codeberg.org/CTNOriginals/colorizer/ansicodes"
)

type Operation int

const (
	ADD Operation = iota
	MUL
	DIV
	REP
	OCT
	DEL
)

func (this Operation) name() string {
	return []string{
		"ADD",
		"MUL",
		"DIV",
		"REP",
		"OCT",
		"DEL",
	}[this]
}

func (this Operation) String() string {
	var colors = []ansicodes.EColors{
		ansicodes.ColorGreen,
		ansicodes.ColorBlue,
		ansicodes.ColorCyan,
		ansicodes.ColorYellow,
		ansicodes.ColorMagenta,
		ansicodes.ColorRed,
	}

	return colors[this].Wrap(this.name())
}
