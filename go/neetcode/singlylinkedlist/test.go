package singlylinkedlist

import (
	"fmt"
	"leetcode_submissions/utils"
	"slices"
	"time"

	"github.com/TwiN/go-color"
)

type DataCall int

const (
	Get DataCall = iota
	Head
	Tail
	Remove
	Values
)

var calls = []string{
	"Get",
	"Head",
	"Tail",
	"Remove",
	"Values",
}

type testCase struct {
	Call   DataCall
	Val    int
	Expect any
}

var tests = [][]testCase{
	{
		{Call: Head, Val: 1, Expect: nil},
		{Call: Tail, Val: 2, Expect: nil},
		{Call: Head, Val: 0, Expect: nil},
		{Call: Remove, Val: 1, Expect: true},
		{Call: Values, Val: 0, Expect: []int{0, 2}},
	},
	{
		{Call: Head, Val: 1, Expect: nil},
		{Call: Head, Val: 2, Expect: nil},
		{Call: Get, Val: 5, Expect: -1},
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var list = NewLinkedList()

		for _, data := range test {
			var startTime = time.Now()
			var result any = nil

			switch data.Call {
			case Get:
				result = list.Get(data.Val)
			case Head:
				list.InsertHead(data.Val)
			case Tail:
				list.InsertTail(data.Val)
			case Remove:
				result = list.Remove(data.Val)
			case Values:
				result = list.GetValues()
			}

			fmt.Printf("%v\n", list.GetValues())

			// fmt.Printf("%v\n%v\n", stack.Stack, stack.Min)
			printResult(data, i, result, startTime)
		}
		println("")
	}
}

func printResult(test testCase, index int, result any, startTime time.Time) {
	var isEqual bool

	if test.Call == Values {
		isEqual = slices.Compare(result.([]int), test.Expect.([]int)) == 0
	} else {
		isEqual = result == test.Expect
	}

	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %s %v %v %s", index, calls[test.Call], test.Val, test.Expect, resultStr)

	utils.Duration(output, startTime)
}
