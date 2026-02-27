package minwindow

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase struct {
	Str string
	Sub string
}
type expectCase = string

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input: inputCase{
			Str: "ABCDEFG",
			Sub: "BFD",
		},
		Expect: "BCDEF",
	},
	{
		Input: inputCase{
			Str: "xyz",
			Sub: "xyz",
		},
		Expect: "xyz",
	},
	{
		Input: inputCase{
			Str: "x",
			Sub: "xy",
		},
		Expect: "",
	},
	{
		Input: inputCase{
			Str: "OUZODYXAZV",
			Sub: "XYZ",
		},
		Expect: "YXAZ",
	},
	{
		Input: inputCase{
			Str: "abc",
			Sub: "c",
		},
		Expect: "c",
	},
	{
		Input: inputCase{
			Str: "a",
			Sub: "a",
		},
		Expect: "a",
	},
	{
		Input: inputCase{
			Str: "a",
			Sub: "aa",
		},
		Expect: "",
	},
	{
		Input: inputCase{
			Str: "ab",
			Sub: "a",
		},
		Expect: "a",
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = minWindow(test.Input.Str, test.Input.Sub)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %v (%v) %s", index, test.Input, test.Expect, resultStr)

	utils.Duration(output, startTime, "\n")
}
