package p1

import (
	"fmt"
	"slices"
	"strings"
)

const (
	Tree   rune = '#'
	Ground rune = '.'
)

type Coord struct {
	X int
	Y int
}

func (this Coord) asArray() []int {
	return []int{this.X, this.Y}
}

func (this Coord) isValid() bool {
	return slices.Contains(this.asArray(), -1)
}
func (this Coord) String() string {
	var builder = strings.Builder{}
	builder.WriteRune('[')

	if this.X >= 0 {
		builder.WriteRune(' ')
	}
	fmt.Fprintf(&builder, "%d", this.X)
	builder.WriteRune(' ')

	if this.Y >= 0 {
		builder.WriteRune(' ')
	}
	fmt.Fprintf(&builder, "%d", this.Y)

	builder.WriteRune(']')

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
		if grid[i][pos.Y] == Tree {
			return Coord{i, pos.Y}
		}
	}

	return Coord{-1, pos.Y}
}

func Solve(input string) int {
	var grid = getGrid(input)
	var squares = 0

	for x, _ := range grid {
		for y, char := range grid[x] {
			if char != Tree {
				continue
			}

			var tl = Coord{x, y}
			var tr = nextInRow(grid, Coord{x, y})
			var bl = nextInColumn(grid, Coord{x, y})
			var br = nextInColumn(grid, Coord{bl.X, y})

			fmt.Printf("%s %s\n%s %s\n\n", tl, tr, bl, br)

			if !(tr.isValid() && bl.isValid() && br.isValid()) {
				continue
			}

			squares += 1
		}
	}

	return squares
}
