package sudoku

import (
	"fmt"
	"leetcode_submissions/utils"
	"strings"
	"time"

	"github.com/TwiN/go-color"
)

type testCase struct {
	Board  [][]byte
	Expect [][]byte
}

// \[(.{11})\],?
// []byte($1),\n

var tests []testCase = []testCase{
	// {
	// 	[][]byte{
	// 		[]byte("53..7...."),
	// 		[]byte("6..195..."),
	// 		[]byte(".98....6."),
	// 		[]byte("8...6...3"),
	// 		[]byte("4..8.3..1"),
	// 		[]byte("7...2...6"),
	// 		[]byte(".6....28."),
	// 		[]byte("...419..5"),
	// 		[]byte("....8..79"),
	// 	},
	// 	[][]byte{
	// 		[]byte("534678912"),
	// 		[]byte("672195348"),
	// 		[]byte("198342567"),
	// 		[]byte("859761423"),
	// 		[]byte("426853791"),
	// 		[]byte("713924856"),
	// 		[]byte("961537284"),
	// 		[]byte("287419635"),
	// 		[]byte("345286179"),
	// 	},
	// },
	{
		[][]byte{
			[]byte("..9748..."),
			[]byte("7........"),
			[]byte(".2.1.9..."),
			[]byte("..7...24."),
			[]byte(".64.1.59."),
			[]byte(".98...3.."),
			[]byte("...8.3.2."),
			[]byte("........6"),
			[]byte("...2759.."),
		},
		[][]byte{
			[]byte("519748632"),
			[]byte("783652419"),
			[]byte("426139875"),
			[]byte("357986241"),
			[]byte("264317598"),
			[]byte("198524367"),
			[]byte("975863124"),
			[]byte("832491756"),
			[]byte("641275983"),
		},
	},
}

/*
..9748...
7..6.2...
.2.1.9...
..7986241
264317598
198524367
...863.2.
...491..6
...2759..
*/

var original [][]byte
var expected [][]byte

func Test() {
	// defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		original = make([][]byte, 9)
		expected = test.Expect
		for i := range 9 {
			original[i] = make([]byte, 9)
			copy(original[i], test.Board[i])
		}

		solveSudoku(test.Board)
		fmt.Printf("\n%s\n", rawBoardDiff(test.Board))

		utils.Duration(fmt.Sprintf("TestCase %d", i), startTime)
	}
}

func rawBoardDiff(board [][]byte) string {
	var out = make([]string, len(board))

	for i, row := range board {
		var diff string

		for j, cell := range row {
			var orig = original[i][j]
			var expect = expected[i][j]
			var c string = utils.If(
				cell == orig && cell != 46,
				color.White,
				utils.If(
					cell == expect,
					color.Green,
					color.Red,
				),
			)

			diff += fmt.Sprintf("%s%s", color.Colorize(c, string(cell)),
				utils.If(
					(j+1)%3 == 0 && j != len(row)-1,
					" | ",
					"  ",
				),
			)
		}

		out[i] = diff
		if (i+1)%3 == 0 && i != len(board)-1 {
			out[i] += "\n" + strings.Repeat("─", 9*3)
		}
	}

	return strings.Join(out, "\n")
}

func BoardDiff(board Board) {
	var out [][]byte = make([][]byte, 9)

	for i := range out {
		out[i] = make([]byte, 9)
	}

	board.ForEachCell(func(cell *Cell) {

		out[cell.RowI][cell.ColI] = cell.Val
	})

	fmt.Printf("%s\n", rawBoardDiff(out))
}
