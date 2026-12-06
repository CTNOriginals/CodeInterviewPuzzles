package p2

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase = string
type expectCase = int

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input:  "vrvbvg",
		Expect: 33,
	},
	{
		Input:  "groovyyoyo",
		Expect: 55,
	},
	// {
	// 	Input:  "roygbvroygbvroygbv",
	// 	Expect: 103,
	// },
	// {
	// 	Input:  advantofcode.ColorDistance,
	// 	Expect: 418,
	// },
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = solver(test.Input)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%s: %v (%v) %s", color.InBlue(index), test.Input, test.Expect, resultStr)

	utils.Duration(output, startTime, "\n")
}
