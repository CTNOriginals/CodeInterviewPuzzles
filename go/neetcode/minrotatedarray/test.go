package minrotatedarray

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase struct {
	Nums   []int
	Target int
}
type expectCase = int

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input: inputCase{
			Nums:   []int{1, 2, 3, 4, 5, 6, 7, 8, 9},
			Target: 8,
		},
		Expect: 7,
	},
	{
		Input: inputCase{
			Nums:   []int{-1, 0, 2, 4, 6, 8},
			Target: 4,
		},
		Expect: 3,
	},
	{
		Input: inputCase{
			Nums:   []int{-1, 0, 2, 4, 6, 8},
			Target: 3,
		},
		Expect: -1,
	},
	{
		Input: inputCase{
			Nums:   []int{-1, 0, 3, 5, 9, 12},
			Target: 9,
		},
		Expect: 4,
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = search(test.Input.Nums, test.Input.Target)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %v:%d (%v) %s", index, test.Input.Nums, test.Input.Target, test.Expect, resultStr)

	utils.Duration(output, startTime)
}
