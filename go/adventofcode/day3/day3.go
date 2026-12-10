package day3

import (
	"fmt"
	"leetcode_submissions/adventofcode"
	"leetcode_submissions/adventofcode/day3/p1"
	"leetcode_submissions/adventofcode/day3/p2"
)

var solvers = adventofcode.PartSolver{
	adventofcode.P1: p1.Solve,
	adventofcode.P2: p2.Solve,
}

func Test(part adventofcode.Part) {
	adventofcode.Test(solvers[part], tests[part])
}
func Solve(part adventofcode.Part) {
	fmt.Printf("Solving Part %d:\n", part)
	adventofcode.Solve(solvers[part], data)
}

func init() {
	adventofcode.Entries = append(adventofcode.Entries, adventofcode.Entry{
		Name:  "day3",
		Test:  Test,
		Cases: tests,
		Solve: Solve,
	})
}
