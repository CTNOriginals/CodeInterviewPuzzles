package groupanagrams

import (
	"fmt"
	"leetcode_submissions/utils"
	"slices"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase = []string
type expectCase = [][]string

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input:  inputCase{},
		Expect: expectCase{},
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = groupAnagrams(test.Input)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = true

	for i, group := range test.Expect {
		if slices.Compare(group, result[i]) != 0 {
			isEqual = false
			break
		}
	}

	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %v %s", index, test.Input, resultStr)

	utils.Duration(output, startTime)
}
