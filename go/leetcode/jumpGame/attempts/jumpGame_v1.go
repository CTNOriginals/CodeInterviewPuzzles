package jumpgame_attempts

//#region Tests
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
		// {Slice: []int{1, 1, 1}, Expect: true},
		// {Slice: []int{2, 0, 0}, Expect: true},
		// {Slice: []int{2, 5, 0, 0}, Expect: true},
		// {Slice: []int{3, 2, 4, 2, 0}, Expect: true},
		// {Slice: []int{2, 3, 1, 1, 4}, Expect: true},
		// {Slice: []int{3, 2, 1, 0, 4}, Expect: false},
		// {Slice: []int{4, 3, 2, 1, 0, 0}, Expect: true},
		{Slice: []int{12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0, 0}, Expect: true},
		// {
		// 	Slice:  []int{30, 29, 28, 27, 26, 25, 24, 23, 22, 21, 20, 19, 18, 17, 16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0, 0},
		// 	Expect: false,
		// },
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

//#endregion

type JumpPositionList []JumpPosition

func (this JumpPositionList) AsValues() []int {
	var list []int = make([]int, len(this))

	for i, pos := range this {
		list[i] = pos.Val
	}

	return list
}

type JumpPosition struct {
	List  *JumpPositionList
	Val   int
	Index int
}

func (this JumpPosition) ListAhead() JumpPositionList {
	return (*this.List)[this.Index:]
}

func (this JumpPosition) String() string {
	var ahead = this.ListAhead()
	return fmt.Sprintf("%s: %d > %v\n", color.InBlue(this.Index), this.Val, ahead[min(1, len(ahead)):].AsValues())
}

func (this JumpPosition) canJumpOnce() bool {
	var list = this.ListAhead()

	if len(list) == 1 {
		return true
	}

	if this.Val == 0 {
		return false
	}

	for jumps := this.Val; jumps >= 1; jumps-- {
		if jumps > len(list) {
			continue
		}

		if jumps == len(list) {
			return true
		} else {
			return false
		}
	}

	return false
}

func (this JumpPosition) walk(valid chan bool) {
	var list = this.ListAhead()

	// fmt.Print(this)

	for jumps := this.Val; jumps >= 1; jumps-- {
		if jumps >= len(list) {
			continue
		}

		var pos = (list)[jumps]

		if pos.canJumpOnce() {
			valid <- true
			break
		}

		var child = make(chan bool, 1)
		go pos.walk(child)

		if <-child == true {
			valid <- true
			break
		}
	}

	valid <- false
}

func canJump(nums []int) (valid bool) {
	var list JumpPositionList = make(JumpPositionList, len(nums))

	for i, val := range nums {
		list[i] = JumpPosition{List: &list, Val: val, Index: i}
	}

	if list[0].canJumpOnce() {
		// fmt.Printf("%v", list)
		fmt.Printf("Can jump once!\n")
		return true
	}

	var pos = make(chan bool, 1)
	go list[0].walk(pos)

	return <-pos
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
