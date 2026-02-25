package minrotatedarray

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase []int
type expectCase = int

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input:  inputCase{3, 4, 5, 6, 1, 2},
		Expect: 1,
	},
	{
		Input:  inputCase{4, 5, 6, 7, 0, 1, 2, 3},
		Expect: 0,
	},
	{
		Input:  inputCase{4, 5, 6, 7},
		Expect: 4,
	},
	{
		Input:  inputCase{4, 5, 6, 7, 3},
		Expect: 4,
	},
	{
		Input:  inputCase{1},
		Expect: 1,
	},
	{
		Input:  inputCase{1, 2},
		Expect: 1,
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = findMin(test.Input)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %v (%v) %s", index, test.Input, test.Expect, resultStr)

	utils.Duration(output, startTime)
}
