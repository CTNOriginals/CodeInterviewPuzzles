package p1

import (
	"fmt"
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

func (this Coord) asArray() []int {
	return []int{this.X, this.Y}
}

func (this Coord) isValid() bool {
	return this.X > -1 && this.Y > -1
}
func (this Coord) get(grid Grid) Object {
	return grid[this.X][this.Y]
}

func (this Coord) String() string {
	var builder = strings.Builder{}

	if this.X < 0 {
		builder.WriteRune('x')
	} else {
		fmt.Fprintf(&builder, "%d", this.X)
	}

	builder.WriteRune('.')

	if this.Y < 0 {
		builder.WriteRune('x')
	} else {
		fmt.Fprintf(&builder, "%d", this.Y)
	}

	return builder.String()
}

type Row = []rune
type Grid = []Row

func getGrid(input string) Grid {
	var lines = strings.Split(input, "\n")
	var grid = make([][]rune, len(lines))

	for i, row := range lines {
		grid[i] = []rune(row)
	}

	return grid
}

func nextInRow(grid Grid, pos Coord) Coord {
	for i := pos.Y + 1; i < len(grid[pos.X]); i++ {
		if grid[pos.X][i] == Tree {
			return Coord{pos.X, i}
		}
	}

	return Coord{pos.X, -1}
}
func nextInColumn(grid Grid, pos Coord) Coord {
	for i := pos.X + 1; i < len(grid); i++ {
		if i < 0 || pos.Y < 0 {
			break
		}
		if grid[i][pos.Y] == Tree {
			return Coord{i, pos.Y}
		}
	}

	return Coord{-1, pos.Y}
}

func Solve(input string) int {
	var grid = getGrid(input)
	var squares = 0

	for x := range grid {
		for y, char := range grid[x] {
			if char != Tree {
				continue
			}

			var tl = Coord{x, y}
			// fmt.Printf("tl: %s\n", tl)
			var tr = nextInRow(grid, Coord{x, y})
			// fmt.Printf("tr: %s\n", tr)
			var bl = nextInColumn(grid, Coord{x, y})
			// fmt.Printf("bl: %s\n", bl)
			var br = Coord{bl.X, tr.Y}
			// fmt.Printf("br: %s\n\n", br)

			if !(tr.isValid() && bl.isValid() && br.isValid()) {
				continue
			}

			squares += 1
			fmt.Printf("%s|%s\n%s|%s = %v\n\n", tl, tr, bl, br, string([]rune{tl.get(grid), tr.get(grid), bl.get(grid), br.get(grid)}))
		}
	}

	return squares
}
