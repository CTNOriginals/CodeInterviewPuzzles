package adventofcode

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"

	"github.com/TwiN/go-color"
)

type TestCase struct {
	Input    Input
	Expect   Output
	Stringer func(input Input) string
}
type TestParts = map[Part][]TestCase

func Test(solver FnSolver, tests []TestCase) {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = solver(test.Input)

		printResult(test, i, result, startTime)
	}
}

func Solve(solver FnSolver, data string) {
	Test(solver, []TestCase{{
		Input:  data,
		Expect: 418,
	}})
}

func printResult(test TestCase, index int, result Output, startTime time.Time) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))

	var input = test.Input
	if test.Stringer != nil {
		input = test.Stringer(input)
	}

	var output = fmt.Sprintf("%s: %v (%v) %s", color.InBlue(index), input, test.Expect, resultStr)

	utils.Duration(output, startTime, "\n")
}
