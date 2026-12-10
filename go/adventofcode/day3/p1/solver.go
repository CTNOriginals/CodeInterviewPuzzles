package p1

import (
	"strings"
)

type Object = rune

const (
	Ground Object = '.'
	Tree   Object = '#'
)

type Row []rune

func (this Row) nextTree(start int) int {
	for i := start; i < len(this); i++ {
		if this[i] == Tree {
			return i
		}
	}

	return -1
}

type Grid []Row

// func (this Grid) get(x int, y int) string {
// 	return string(this[x][y])
// }

// Returns the index of the next tree in the current row.
// or -1 if there is none.
func (this Grid) getTreesInLine(x, y int) (int, int) {
	var coords = make([]int, 2)

	for i := x; i < len(this[x]); i++ {
	}

	return coords[0], coords[1]
}

func (this Grid) forEach(fn func(x int, y int, row Row, cell rune)) {
	for x := range this {
		for y, cell := range this[x] {
			fn(x, y, this[x], cell)
		}
	}
}

func Solve(input string) int {
	var lines = strings.Split(input, "\n")
	var grid Grid = make(Grid, len(lines))

	for x := range lines {
		grid[x] = make(Row, len(lines[x]))

		for y, char := range lines[x] {
			grid[x][y] = char
		}
	}

	grid.forEach(func(x, y int, row Row, cell rune) {
		if cell != Tree {
			return
		}

		// var pos = x

		// for pos = row.nextTree(pos); pos > -1; {

		// }
	})

	return 1
}
