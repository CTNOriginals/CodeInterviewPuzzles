package p1

import (
	"fmt"
	"strings"
)

type Object = rune

const (
	Ground Object = '.'
	Tree   Object = '#'
)

type Coord [2]int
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

// Returns the row index that contains a tree on the same pos as y
func (this Grid) getNextTreeInColumn(x, y int) int {
	for pos := x + 1; pos < len(this); pos++ {
		var row = this[pos]

		if y >= len(row) {
			break
		}

		if row[y] == Tree {
			return pos
		}
	}

	return -1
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
	var squares = 0

	for x := range lines {
		grid[x] = make(Row, len(lines[x]))

		for y, char := range lines[x] {
			grid[x][y] = char
		}
	}

	for x, row := range grid {
		var pos = row.nextTree(0)

		for next := row.nextTree(pos + 1); next > -1 && pos < len(grid[x])-1; {
			var ypos = grid.getNextTreeInColumn(x, pos)
			var ynext = grid.getNextTreeInColumn(x, next)
			// fmt.Printf("%d -> %d\n", ypos, ynext)

			if ypos > -1 && ynext > -1 {
				fmt.Printf("%d %d\n%d %d\n\n", pos, next, ypos, ynext)
				squares += 1
			}

			pos += next
		}
	}

	// grid.forEach(func(x, y int, row Row, cell rune) {
	// 	if cell != Tree {
	// 		return
	// 	}

	// 	var p = x

	// 	for pos := row.nextTree(p); pos > -1; {
	// 		pos = p

	// 	}
	// })

	return squares
}
