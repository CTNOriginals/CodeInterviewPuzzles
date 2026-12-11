package p2

import (
	"leetcode_submissions/adventofcode/day4/p1"
	"strings"
)

func Solve(input string) int {
	var seq p1.Sequence = p1.Sequence(strings.Join(strings.Split(input, "\n"), ""))
	var pat = seq.Generate()

	return len(pat)
}
