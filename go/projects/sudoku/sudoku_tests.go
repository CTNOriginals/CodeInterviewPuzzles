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
	{
		[][]byte{
			[]byte("53..7...."),
			[]byte("6..195..."),
			[]byte(".98....6."),
			[]byte("8...6...3"),
			[]byte("4..8.3..1"),
			[]byte("7...2...6"),
			[]byte(".6....28."),
			[]byte("...419..5"),
			[]byte("....8..79"),
		},
		[][]byte{
			[]byte("534678912"),
			[]byte("672195348"),
			[]byte("198342567"),
			[]byte("859761423"),
			[]byte("426853791"),
			[]byte("713924856"),
			[]byte("961537284"),
			[]byte("287419635"),
			[]byte("345286179"),
		},
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var orig [][]byte = make([][]byte, 9)
		for i := range 9 {
			orig[i] = make([]byte, 9)
			copy(orig[i], test.Board[i])
		}

		solveSudoku(test.Board)
		fmt.Printf("\n%s\n", boardDiff(test.Board, orig, test.Expect))

		utils.Duration(fmt.Sprintf("TestCase %d", i), startTime)
	}
}

func boardDiff(board [][]byte, original [][]byte, expected [][]byte) string {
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
