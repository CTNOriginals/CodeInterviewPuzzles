package p1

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
		Input:  "roygbv",
		Expect: 11,
	},
	{
		Input:  "vbgyor",
		Expect: 30,
	},
	{
		Input:  "vvvvvv",
		Expect: 35,
	},
	// {
	// 	Input:  colordistance.Data,
	// 	Expect: 418,
	// },
}

func Test(data ...inputCase) {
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
