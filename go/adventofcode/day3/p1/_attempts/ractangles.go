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

func (this Coord) equals(other Coord) bool {
	return this.X == other.X && this.Y == other.Y
}

type Matrix struct {
	TL Coord
	TR Coord
	BL Coord
	BR Coord
}

func (this Matrix) equals(other Matrix) bool {
	return this.TL.equals(other.TL) &&
		this.TR.equals(other.TR) &&
		this.BL.equals(other.BL) &&
		this.BR.equals(other.BR)
}

type Row = []rune
type Grid = []Row

func searchSquares(grid Grid, pos Coord) []Matrix {
	var inline = make([]Coord, 0)
	var squares = make([]Matrix, 0)

	for y := pos.Y + 1; y < len(grid[pos.X]); y++ {
		if grid[pos.X][y] == Tree {
			inline = append(inline, Coord{pos.X, y})
		}
	}

	for x := pos.X + 1; x < len(grid); x++ {
		var row = grid[x]
		if row[pos.Y] != Tree {
			continue
		}

		for _, next := range inline {
			if row[next.Y] != Tree {
				continue
			}

			squares = append(squares, Matrix{
				TL: pos,
				TR: next,
				BL: Coord{x, pos.Y},
				BR: Coord{x, next.Y},
			})

			// fmt.Printf("%d: %v %v\n   [%d %d] [%d %d]\n\n", len(squares), pos, next, x, pos.Y, x, next.Y)
		}
	}

	return squares
}

func Solve(input string) int {
	var rows = strings.Split(input, "\n")
	var grid = make(Grid, len(rows))
	var squares = make([]Matrix, 0)

	for i, row := range rows {
		grid[i] = []rune(row)
	}

	for x := range grid {
		for y, char := range grid[x] {
			if char != Tree {
				continue
			}

			squares = append(squares, searchSquares(grid, Coord{x, y})...)
		}
	}

	//TODO: remove duplicate matricies
	for i := 0; i < len(squares); i++ {
		for j := i + 1; j < len(squares); j++ {
			if !squares[i].equals(squares[j]) {
				continue
			}

			squares = append(squares[:j], squares[j+1:]...)
		}

		fmt.Printf("%d: %v %v\n   %v %v\n\n", i, squares[i].TL, squares[i].TR, squares[i].BL, squares[i].BR)
	}

	return len(squares)
}
