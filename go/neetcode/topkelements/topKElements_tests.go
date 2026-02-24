package topkelements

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
			Nums:   []int{1, 2, 2, 3, 3, 3},
			Target: 2,
		},
		Expect: []int{2, 3},
	},
	{
		Input: inputCase{
			Nums:   []int{7, 7},
			Target: 1,
		},
		Expect: []int{7},
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = topKFrequent(test.Input.Nums, test.Input.Target)
		var isEqual = slices.Compare(result, test.Expect) == 0

		utils.Duration(fmt.Sprintf("%d: %v %s", i, test.Input, utils.If(isEqual, color.InGreen(result), color.InRed(result))), startTime)
	}
}
