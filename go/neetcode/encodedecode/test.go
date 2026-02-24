package encodedecode

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase = []int

type testCase struct {
	Input  inputCase
	Expect bool
}

var tests []testCase = []testCase{
	{
		Input:  []int{},
		Expect: true,
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = solver(test.Input)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result any, startTime time.Time) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %v %s", index, test.Input, resultStr)

	utils.Duration(output, startTime)
}
