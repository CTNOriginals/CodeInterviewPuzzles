package sudoku

import (
	"fmt"
	"time"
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

func (this Cell) AllCells() (row Row) {
	return append(append(*this.Row, *this.Col...), *this.Cluster...)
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

func (this Row) Values() (row Row) {
	for _, cell := range this {
		if cell.Val == empty {
			continue
		}

		row = append(row, cell)
	}

	return row
}

func (this Row) RemoveDuplicates() (row Row) {
	var seenValues []byte

	for _, cell := range this {
		var seen bool = false
		for _, val := range seenValues {
			if cell.Val != val {
				continue
			}

			seen = true
			break
		}

		if !seen {
			row = append(row, cell)
			seenValues = append(seenValues, cell.Val)
		}
	}

	return row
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

func solveBoard(board Board) {
	var solved = true
	var cells = board.GetEmptyCells()

	for _, cell := range cells {
		var present Row = cell.AllCells().Values().RemoveDuplicates()
		var missing = []byte("123456789")

		for _, c := range present {
			for i, val := range missing {
				if c.Val != val {
					continue
				}

				missing = append(missing[0:i], missing[i+1:]...)
			}
		}
		fmt.Printf("%v\n", missing)

		if len(missing) == 1 {
			cell.Val = missing[0]
			continue
		}

		solved = false
	}

	//TODO program in unique picking
	//> a value that is unique in its own group can be assumed to that position

	if !solved {
		BoardDiff(board)
		time.Sleep(time.Second)
		solveBoard(board)
	}
}

func solveSudoku(input [][]byte) {
	var board Board = NewBoard(input)

	solveBoard(board)

	board.ForEachCell(func(cell *Cell) {
		input[cell.RowI][cell.ColI] = cell.Val
	})
}
