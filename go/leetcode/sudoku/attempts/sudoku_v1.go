package attempts

import (
	"fmt"
)

// #region Cell
type Cell struct {
	Val byte
	Row int
	Col int

	Board   *Board
	Cluster *Cluster
}

func (this Cell) String() string {
	return string(this.Val)
}

func (this Cell) GetCluster() (cluster *Cluster) {
	if this.Cluster != nil {
		return this.Cluster
	}

	cluster = NewCluster()

	var cx = this.Row / 3
	var cy = this.Col / 3

	var rowStart = cx + ((cx * 3) - 1)
	var colStart = cy + ((cy * 3) - 1)

	fmt.Printf("%d:%d %d:%d\n", cx, cy, rowStart, colStart)

	for x := range 3 {
		(*cluster)[x] = make([]*Cell, 3)

		for y := range 3 {
			var cell = this.Board[rowStart+x][colStart+y]
			(*cluster)[x][y] = this.Board[rowStart+x][colStart+y]
			cell.Cluster = cluster
		}
	}

	return cluster
}

func (this Cell) GetRow() *Row {
	return this.Board[this.Row]
}
func (this Cell) GetCol() (col []*Cell) {
	col = make([]*Cell, 9)

	for i, row := range this.Board {
		col[i] = row[this.Col]
	}

	return col
}

//#endregion

// #region Row
type Row [9]*Cell

func NewRow(input [][]byte, index int, board *Board) (row *Row) {
	row = &Row{}
	for i, cell := range input[index] {
		row[i] = &Cell{
			Val:   cell,
			Row:   index,
			Col:   i,
			Board: board,
		}
	}

	return row
}

func (this Row) String() (str string) {
	for _, cell := range this {
		str += fmt.Sprintf("%s ", cell)
	}

	return str
}

//#endregion

// #region Collum
type Col [9]*Cell

func (this Col) String() (str string) {
	for _, cell := range this {
		str += fmt.Sprintf("%s ", cell)
	}

	return str
}

//#endregion

//#region Cluster

type Cluster [][]*Cell

func NewCluster() *Cluster {
	var cluster Cluster = make([][]*Cell, 3)

	for i := range cluster {
		cluster[i] = make([]*Cell, 3)
	}

	return &cluster
}

func (this Cluster) String() (str string) {
	for i, row := range this {
		for _, cell := range row {
			if cell == nil {
				str += "!"
			} else {
				str += cell.String()
			}
		}

		if i < len(this)-1 {
			str += "\n"
		}
	}

	return str
}

//#endregion

// #region Board
type Board [9]*Row

func NewBoard(input [][]byte) (board *Board) {
	board = &Board{}

	for i := range input {
		board[i] = NewRow(input, i, board)

		if (i+1)%3 != 0 {
			continue
		}

		//* Generate cluster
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

//#endregion

func solveSudoku(input [][]byte) {
	var board *Board = NewBoard(input)
	// fmt.Println(board)
	_ = board

	var test = board[4][4]
	fmt.Println(test)
	fmt.Println(test.GetCluster().String())
}
