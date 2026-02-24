package minstack

import (
	"leetcode_submissions/utils"
)

type DataCall int

const (
	Push DataCall = iota
	Pop
	Top
	Min
)

type testCase struct {
	Call   DataCall
	Val    int
	Expect int
}

var tests = []testCase{
	{Call: Push, Val: 1, Expect: -1},
	{Call: Push, Val: 2, Expect: -1},
	{Call: Push, Val: 0, Expect: -1},
	{Call: Min, Val: -1, Expect: 0},
	{Call: Pop, Val: -1, Expect: -1},
	{Call: Top, Val: -1, Expect: 2},
	{Call: Min, Val: -1, Expect: 1},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	// for i, test := range tests {
	// 	var startTime = time.Now()

	// 	// var result = solver(test.Input)

	// 	// printResult(test, i, result, startTime)
	// }
}

// func printResult(test testCase, index int, result int, startTime time.Time) {
// 	var isEqual = result == test.Expect
// 	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
// 	var output = fmt.Sprintf("%d: %v %s", index, test.Input, resultStr)

// 	utils.Duration(output, startTime)
// }
