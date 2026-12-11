/*
Input: a single list of buttons, each written in square brackets and separated by spaces.

Start: The display shows 0. The number 0 counts as reachable with zero presses.

Goal: Find every distinct number reachable using at most three button presses in total,
then sum them. Each value counts once, and you can press the same button more than once.

Example: the input is [9] [*9] [/2] [1->9] [oct] [bksp].
It reaches 22 distinct numbers, from 0 up to 999, and their sum is 4268.
*/
package day5

import (
	"leetcode_submissions/adventofcode"
	"leetcode_submissions/adventofcode/day5/p1"
	"leetcode_submissions/adventofcode/day5/p2"
)

var solvers = adventofcode.PartSolver{
	adventofcode.P1: p1.Solve,
	adventofcode.P2: p2.Solve,
}

func Test(part adventofcode.Part) {
	adventofcode.Test(solvers[part], tests[part])
}
func Solve(part adventofcode.Part) {
	adventofcode.Solve(solvers[part], data)
}

func init() {
	adventofcode.Entries = append(adventofcode.Entries, adventofcode.Entry{
		Name:  "day5",
		Test:  Test,
		Cases: tests,
		Solve: Solve,
	})
}
