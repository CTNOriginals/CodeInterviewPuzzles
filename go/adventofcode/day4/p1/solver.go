package p1

import (
	"strings"
)

const BLANK rune = '?'

var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

type Sequence []rune

func (this Sequence) colors() Sequence {
	var seq = make(Sequence, 0)

	for _, char := range this {
		if char != BLANK {
			seq = append(seq, char)
		}
	}

	return seq
}

func (this Sequence) test(pattern Sequence) bool {
	if len(this.colors()) == 0 {
		return true
	}

	printCompare(this, pattern)

	for i, char := range this {
		if char == BLANK {
			continue
		}
		var pat = pattern[i%(len(pattern))]

		if char != pat {
			return false
		}
	}

	return true
}

func generate(seq Sequence) Sequence {
	var noBlanks = seq.colors()
	seq.test(noBlanks)

	return seq.colors()
}

func Solve(input string) int {
	var lines = strings.Split(input, "\n")
	var total = 0

	for _, line := range lines {
		var pat = generate([]rune(line))
		total += len(pat)
	}

	return total
}
