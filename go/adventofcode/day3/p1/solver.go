package p1

import (
	"strings"
)

type Object = rune

const (
	Tree   Object = '#'
	Ground Object = '.'
)

type Coord struct {
	X int
	Y int
}

func (this Coord) char(grid Grid) Object {
	if this.X >= len(grid) || this.Y >= len(grid[this.X]) {
		return Ground
	}

	return grid[this.X][this.Y]
}

type Row = []rune
type Grid = []Row

func countFromCoord(grid Grid, orig Coord) int {
	var count = 0

	for dist := 1; orig.X+dist < len(grid) && orig.Y+dist < len(grid[orig.X]); dist++ {
		var pos = Coord{orig.X + dist, orig.Y + dist}

		if pos.char(grid) != Tree {
			continue
		}

		var h = Coord{orig.X, orig.Y + dist}
		var v = Coord{orig.X + dist, orig.Y}

		if h.char(grid) != Tree || v.char(grid) != Tree {
			continue
		}

		count += 1
	}

	println("\n")

	return count
}

func Solve(input string) int {
	var rows = strings.Split(input, "\n")
	var grid = make(Grid, len(rows))
	var count = 0

	for i, row := range rows {
		grid[i] = []rune(row)
	}

	for x, row := range grid {
		for y, char := range row {
			if char != Tree {
				continue
			}

			count += countFromCoord(grid, Coord{x, y})
		}
	}

	return count
}
