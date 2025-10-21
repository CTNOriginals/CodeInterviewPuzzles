package leet

import (
	"fmt"
)

type TestCase struct {
	Slice  []int
	Expect bool
}

func TestJumpGame() {
	var tests = []TestCase{
		{Slice: []int{2, 3, 1, 1, 4}, Expect: true},
		{Slice: []int{3, 2, 1, 0, 4}, Expect: false},
	}

	for _, test := range tests {
		fmt.Printf("%+v: %t\n\n", test.Slice, canJump(test.Slice))
	}
}

func canJump(nums []int) bool {
	return false
}
