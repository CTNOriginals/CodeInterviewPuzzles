package reversepolishnotation

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase = []string
type expectCase = int

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input:  inputCase{"1", "2", "+"},
		Expect: 3,
	},
	{
		Input:  inputCase{"10", "2", "-"},
		Expect: 8,
	},
	{
		Input:  inputCase{"8", "42", "+"},
		Expect: 50,
	},
	{
		Input:  inputCase{"3", "2", "+", "4", "-"},
		Expect: 1,
	},
	{
		Input:  inputCase{"1", "2", "+", "3", "*", "4", "-"},
		Expect: 5,
	},
	{
		Input:  inputCase{"4", "13", "5", "/", "+"},
		Expect: 6,
	},
	{
		Input:  inputCase{"10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"},
		Expect: 22,
	},
	{
		Input:  inputCase{"3", "-4", "+"},
		Expect: -1,
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = evalRPN(test.Input)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %v (%d) %s", index, test.Input, test.Expect, resultStr)

	utils.Duration(output, startTime)
}
