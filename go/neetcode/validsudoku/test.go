package validsudoku

import (
	"fmt"
	"leetcode_submissions/utils"
	"strings"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase = [][]byte
type expectCase = bool

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input: inputCase{
			[]byte("12..3...."),
			[]byte("4..5....."),
			[]byte(".98.....3"),
			[]byte("5...6...4"),
			[]byte("...8.3..5"),
			[]byte("7...2...6"),
			[]byte("......2.."),
			[]byte("...419..8"),
			[]byte("....8..79"),
		},
		Expect: true,
	},
	{
		Input: inputCase{
			[]byte("12..3...."),
			[]byte("4..5....."),
			[]byte(".91.....3"),
			[]byte("5...6...4"),
			[]byte("...8.3..5"),
			[]byte("7...2...6"),
			[]byte("......2.."),
			[]byte("...419..8"),
			[]byte("....8..79"),
		},
		Expect: false,
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		for _, row := range test.Input {
			fmt.Println(strings.Join(strings.Split(string(row), ""), "  "))
		}
		fmt.Println(" ")
		var result = isValidSudoku(test.Input)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %s", index, resultStr)

	utils.Duration(output, startTime)
}
