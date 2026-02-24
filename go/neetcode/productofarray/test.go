package productofarray

import (
	"fmt"
	"leetcode_submissions/utils"
	"slices"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase = []int
type expectCase = []int

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input:  inputCase{1, 2, 4, 6},
		Expect: expectCase{48, 24, 12, 8},
	},
	{
		Input:  inputCase{-1, 0, 1, 2, 3},
		Expect: expectCase{0, -6, 0, 0, 0},
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = productExceptSelf(test.Input)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = slices.Compare(result, test.Expect) == 0
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %v %s", index, test.Input, resultStr)

	utils.Duration(output, startTime)
}
