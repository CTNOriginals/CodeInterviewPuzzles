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
		{Slice: []int{0}, Expect: true},
		{Slice: []int{0, 1}, Expect: false},
		{Slice: []int{2, 3, 1, 1, 4}, Expect: true},
		{Slice: []int{3, 2, 1, 0, 4}, Expect: false},
		{
			Slice:  []int{20, 19, 18, 17, 16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0, 0},
			Expect: false,
		},
	}

	for i, test := range tests {
		doTest(test, i)
	}
}

func doTest(test TestCase, index int) {
	defer utils.Duration(utils.Track(fmt.Sprintf("TestCase %d", index)))

	var result = canJump(test.Slice)
	fmt.Printf("%+v: %s\n", test.Slice, utils.If(result == test.Expect, color.InGreen(result), color.InRed(result)))
}

var initial = 0

func canJump(nums []int) bool {
	if len(nums) == 1 {
		return true
	}

	if nums[0] == 0 {
		return false
	}

	for jumps := nums[0]; jumps >= 1; jumps-- {
		if jumps > len(nums) {
			continue
		}

		if jumps == len(nums)-1 {
			return true
		}

		if canJump(nums[jumps:]) {
			return true
		}
	}

	return false
}


// func canJump(nums []int) bool {
// 	var ret *int = &initial

// 	if len(nums) == 1 {
// 		return true
// 	}

// 	if nums[0] == 0 {
// 		return false
// 	}

// 	go doJump(nums, ret)

// 	return utils.If(*ret == 1, true, false)
// }

// func doJump(nums []int, ret *int) {
// 	for jumps := nums[0]; jumps >= 1; jumps-- {
// 		if jumps > len(nums) {
// 			continue
// 		}

// 		if jumps == len(nums)-1 {
// 			*ret |= 1
// 			return
// 		}

// 		if canJump(nums[jumps:]) {
// 			*ret |= 1
// 			return
// 		}
// 	}
// }
