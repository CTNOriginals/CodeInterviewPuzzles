package validpalendrome

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase = string
type expectCase = bool

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input:  "abccba",
		Expect: true,
	},
	{
		Input:  "abcDcba",
		Expect: true,
	},
	{
		Input:  "Was it a car or a cat I saw?",
		Expect: true,
	},
	{
		Input:  "tab a cat",
		Expect: false,
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = isPalindrome(test.Input)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %v %s", index, test.Input, resultStr)

	utils.Duration(output, startTime)
}
