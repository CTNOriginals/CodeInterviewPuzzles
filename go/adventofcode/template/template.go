package template

import (
	"leetcode_submissions/adventofcode"
	"leetcode_submissions/adventofcode/template/p1"
	"leetcode_submissions/adventofcode/template/p2"
)

var data = adventofcode.Template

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
		Name:  "template",
		Test:  Test,
		Cases: tests,
		Solve: Solve,
	})
}
