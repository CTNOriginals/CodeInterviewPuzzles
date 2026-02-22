package twosum

import (
	"fmt"
	"leetcode_submissions/utils"
	"slices"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase struct {
	Nums   []int
	Target int
}

type testCase struct {
	Input  inputCase
	Expect []int
}

var tests []testCase = []testCase{
	{
		Input: inputCase{
			Nums:   []int{3, 4, 5, 6},
			Target: 7,
		},
		Expect: []int{0, 1},
	},
	{
		Input: inputCase{
			Nums:   []int{4, 5, 6},
			Target: 10,
		},
		Expect: []int{0, 2},
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = twoSum(test.Input.Nums, test.Input.Target)
		var isEqual = slices.Compare(result, test.Expect) == 0

		utils.Duration(fmt.Sprintf("%d: %v %s", i, test.Input, utils.If(isEqual, color.InGreen(result), color.InRed(result))), startTime)
	}
}
