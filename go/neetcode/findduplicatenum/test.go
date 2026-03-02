package findduplicatenum

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase = []int
type expectCase = int

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input:  inputCase{1, 2, 3, 2, 2},
		Expect: 2,
	},
	{
		Input:  inputCase{1, 2, 3, 4, 4},
		Expect: 4,
	},
	{
		Input:  inputCase{1, 3, 4, 2, 2},
		Expect: 2,
	},
	{
		Input:  inputCase{1, 2, 3, 4, 5, 6, 7, 8, 9, 8, 10},
		Expect: 8,
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = findDuplicate(test.Input)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%s: %v (%v) %s", color.InBlue(index), test.Input, test.Expect, resultStr)

	utils.Duration(output, startTime, "\n")
}
