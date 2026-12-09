package template

import (
	advantofcode "leetcode_submissions/advant-of-code"
	"leetcode_submissions/advant-of-code/template/p1"
	"leetcode_submissions/advant-of-code/template/p2"
)

var data = advantofcode.Template

var solvers = advantofcode.PartSolver{
	advantofcode.P1: p1.Solve,
	advantofcode.P2: p2.Solve,
}

func Test(part advantofcode.Part) {
	advantofcode.Test(solvers[part], tests[part])
}
func Solve(part advantofcode.Part) {
	advantofcode.Solve(solvers[part], data)
}
