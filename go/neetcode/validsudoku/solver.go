package validsudoku

import "fmt"

type RawBoard [][]byte

type Region []*Cell

func (this Region) String() string {
	var str = make([]byte, 9)

	for _, cell := range this {
		str = append(str, cell.Val)
	}

	return string(str)
}

func (this Region) IsValid() bool {
	var seen = []byte{}

	for _, cell := range this {
		if cell.Val == '.' {
			continue
		}

		for _, val := range seen {
			if cell.Val == val {
				return false
			}
		}

		seen = append(seen, cell.Val)
	}

	return true
}

type Cell struct {
	Val  byte
	RowI int
	ColI int

	Board *Board
}

func NewCell(board *Board, val byte, x int, y int) *Cell {
	return &Cell{
		Val:   val,
		RowI:  x,
		ColI:  y,
		Board: board,
	}
}

func (this Cell) Row() Region {
	return (*this.Board)[this.RowI]
}

func (this Cell) Col() Region {
	var col = make(Region, 9)

	this.Board.ForEachCell(func(cell *Cell) {
		if cell.ColI != this.ColI {
			return
		}

		col[cell.RowI] = cell
	})

	return col
}

func (this Cell) Cluster() Region {
	var cluster = make(Region, 9)

	var cx = this.RowI / 3
	var cy = this.ColI / 3

	for x := range 3 {
		for y := range 3 {
			cluster[(x*3)+y] = (*this.Board)[(cx*3)+x][(cy*3)+y]
		}
	}

	return cluster
}

func (this Cell) IsValid() bool {
	return this.Row().IsValid() && this.Col().IsValid() && this.Cluster().IsValid()
}

type Board []Region

func NewBoard(raw RawBoard) *Board {
	var board = make(Board, 9)

	for x := range raw {
		board[x] = make(Region, 9)

		for y := range raw[x] {
			board[x][y] = NewCell(&board, raw[x][y], x, y)
		}
	}

	return &board
}

func (this Board) ForEachCell(fn func(cell *Cell)) {
	for x := range this {
		for y := range this[x] {
			fn(this[x][y])
		}
	}
}

func isValidSudoku(board [][]byte) bool {
	var format = NewBoard(board)
	var testCell = (*format)[2][2]

	fmt.Printf("%v\n", testCell.Row().String())
	fmt.Printf("%v\n", testCell.Col().String())
	fmt.Printf("%v\n", testCell.Cluster().String())
	fmt.Printf("%v\n", testCell.Cluster().IsValid())

	for x := range len(board) {
		for y := range len(board) {
			var cell = (*format)[x][y]

			if !cell.IsValid() {
				return false
			}
		}
	}

	return true
}
