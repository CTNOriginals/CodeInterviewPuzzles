package sudoku

import (
	"fmt"
	"leetcode_submissions/utils"
	"strings"
	"time"

	"github.com/TwiN/go-color"
)

type testCase struct {
	Board  Board
	Expect Board
}

// \[(.{11})\],?
// row($1),\n

var tests []testCase = []testCase{
	{
		Board{
			Row("53..7...."),
			Row("6..195..."),
			Row(".98....6."),
			Row("8...6...3"),
			Row("4..8.3..1"),
			Row("7...2...6"),
			Row(".6....28."),
			Row("...419..5"),
			Row("....8..79"),
		},
		Board{
			Row("534678912"),
			Row("672195348"),
			Row("198342567"),
			Row("859761423"),
			Row("426853791"),
			Row("713924856"),
			Row("961537284"),
			Row("287419635"),
			Row("345286179"),
		},
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var orig Board = make(Board, len(test.Board))
		copy(orig, test.Board)

		solveSudoku(test.Board)
		fmt.Printf("%s\n", boardDiff(test.Board, orig, test.Expect))

		utils.Duration(fmt.Sprintf("TestCase %d", i), startTime)
	}
}

func boardDiff(board Board, original Board, expected Board) string {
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

			diff += fmt.Sprintf("%s%s%s", c,
				utils.If(
					(i+1)%3 == 0 && i != len(board)-1,
					color.InUnderline(string(cell)),
					string(cell),
				),
				utils.If(
					(j+1)%3 == 0 && j != len(row)-1,
					color.InBlack("|"),
					" ",
				),
			)
		}

		out[i] = diff
	}

	return strings.Join(out, "\n")
}
