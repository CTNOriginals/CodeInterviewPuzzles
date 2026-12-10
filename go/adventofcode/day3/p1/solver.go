package p1

import "strings"

const (
	Tree   rune = '#'
	Ground rune = '.'
)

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

func findNextTree(row Row, start int) int {
	for i := start; i < len(row); i++ {
		if row[i] == Tree {
			return i
		}
	}

	return -1
}

func Solve(input string) int {
	var grid = getGrid(input)
	var squares = 0

	for x, row := range grid {
		for y, char := range grid[x] {
			if char != Tree {
				continue
			}

			var next = findNextTree(row, y)
			if next > -1 {

			}
		}
	}

	return squares
}
