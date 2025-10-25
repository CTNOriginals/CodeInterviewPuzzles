package sudoku

import (
	"fmt"
)

const empty byte = 46

// #region Cell
type Cell struct {
	Val  byte
	RowI int
	ColI int

	Board   *Board
	Row     *Row
	Col     *Row
	Cluster *Row
}

func (this Cell) String() string {
	return string(this.Val)
}

//#endregion

// #region Row
type Row []*Cell

func NewRow(input [][]byte, index int, board Board) Row {
	var row = make(Row, 9)
	for i, cell := range input[index] {
		row[i] = &Cell{
			Val:   cell,
			RowI:  index,
			ColI:  i,
			Board: &board,
			Row:   &row,
		}
	}

	return row
}
func NewEmptyRow() Row {
	var row Row = make([]*Cell, 9)

	return row
}

func (this Row) String() (str string) {
	for _, cell := range this {
		str += fmt.Sprintf("%s ", cell)
	}

	return str
}

//#endregion

// #region Board
type Board []Row

func NewBoard(input [][]byte) Board {
	var board = make(Board, 9)
	// var board = &b

	for i := range input {
		board[i] = NewRow(input, i, board)

		if (i+1)%3 != 0 {
			continue
		}

		//* Generate cluster
		for clusterI := range 3 {
			var cluster = make(Row, 9)

			var cx = i - (i % 3)
			var cy = (clusterI * 3) - ((clusterI * 3) % 3)

			for x := range 3 {
				for y := range 3 {
					var cell = board[cx+x][cy+y]
					cluster[(x*3)+y] = cell
					cell.Cluster = &cluster
				}
			}
		}
	}

	//* Generate collums
	for _, cell := range board[0] {
		var col = make(Row, 9)

		for i, row := range board {
			col[i] = row[cell.ColI]
			row[cell.ColI].Col = &col
		}
	}

	return board
}

func (this Board) String() (str string) {
	for i, row := range this {
		str += row.String()

		if i < len(this)-1 {
			str += "\n"
		}
	}

	return str
}

func (this Board) ForEachCell(fn func(cell *Cell)) {
	for _, row := range this {
		for _, cell := range row {
			fn(cell)
		}
	}
}
func (this Board) GetEmptyCells() (cells []*Cell) {
	this.ForEachCell(func(cell *Cell) {
		if cell.Val != empty {
			return
		}
		cells = append(cells, cell)
	})

	return cells
}

//#endregion

func solveSudoku(input [][]byte) {
	var board Board = NewBoard(input)
	// fmt.Println(board)
	_ = board

	// var epmtyCells = board.GetEmptyCells()
}
