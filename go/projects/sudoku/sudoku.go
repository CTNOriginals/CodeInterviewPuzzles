package sudoku

import (
	"fmt"
	"time"
)

const empty byte = 46
const offset = 48

type Mask uint16

func (this Mask) Invert() Mask {
	return this ^ 0b1111111111
}
func (this Mask) ToValues() (out []byte) {
	out = make([]byte, 0, 9)

	for d := byte(1); d <= 9; d++ {
		if this&(1<<d) != 0 {
			out = append(out, d+offset)
		}
	}

	return out
}

var testCells [][2]int = [][2]int{
	{0, 8},
	// {4, 3},
	// {4, 5},
}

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

func (this Cell) IsTest() bool {
	for _, pos := range testCells {
		if this.RowI == pos[0] && this.ColI == pos[1] {
			return true
		}
	}

	return false
}

func (this Cell) AllCells() (row Row) {

	return append(append(*this.Row, *this.Col...), *this.Cluster...)
}

func (this Cell) GetMask() Mask {
	var values = this.AllCells().RemoveEmpty().AsUnique().AsValues()

	var seen Mask = 0 // 0b0000000000

	for _, d := range values {
		seen |= 1 << (d - offset)
	}

	return seen
}

func (this Cell) GetPossibles() (out []byte) {
	return this.GetMask().Invert().ToValues()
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

func (this Row) RemoveEmpty() (row Row) {
	for _, cell := range this {
		if cell.Val == empty {
			continue
		}

		row = append(row, cell)
	}

	return row
}

func (this Row) AsValues() (out []byte) {
	out = make([]byte, len(this))

	for i, cell := range this {
		out[i] = cell.Val
	}

	return out
}

func (this Row) AsUnique() (row Row) {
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

func (this Board) Raw() (raw []byte) {
	for _, row := range this {
		raw = append(raw, []byte(row.String())...)
	}

	return raw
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
	var raw = board.Raw()

	for _, cell := range cells {
		if cell.IsTest() {
			fmt.Printf("%d:Row: %s\n%d:Col: %s\nClust: %s\n", cell.RowI, cell.Row, cell.ColI, cell.Col, cell.Cluster)
		}

		var missing []byte = cell.GetPossibles()

		if len(missing) == 1 {
			cell.Val = missing[0]
			continue
		}

		var mask = cell.GetMask().Invert()

		for _, c := range *cell.Cluster {
			if c == cell {
				continue
			}

			//? Filter through all the bits and flip them off if they are no unique
			//< The result is a mask with all the unique bits for this cell compared to its cluster
			mask = mask ^ c.GetMask().Invert()&mask
		}

		var maskVal = mask.ToValues()
		if len(maskVal) == 1 {
			cell.Val = maskVal[0]
			continue
		}

		solved = false
	}

	//TODO program in unique picking
	//> a value that is unique in its own group can be assumed to that position

	if !solved {
		if string(raw) == string(board.Raw()) {
			fmt.Printf("Board solver is stuck\n")
			return
		}
		BoardDiff(board)
		print("\n")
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
