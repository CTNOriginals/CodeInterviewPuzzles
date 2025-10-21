package projects

import (
	"fmt"
	"leetcode_submissions/utils"

	"github.com/TwiN/go-color"
)

type TestCase struct {
	Slice  []int
	Expect bool
}

func Test_JumpGame() {
	var tests = []TestCase{
		{Slice: []int{2, 3, 1, 1, 4}, Expect: true},
		{Slice: []int{3, 2, 1, 0, 4}, Expect: false},
	}

	for _, test := range tests {
		var result = canJump(test.Slice)
		fmt.Printf("%+v: %s\n", test.Slice, utils.If(result == test.Expect, color.InGreen(result), color.InRed(result)))
	}
}

func canJump(nums []int) bool {
	return false
}
