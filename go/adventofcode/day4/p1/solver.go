package p1

import (
	"fmt"
	"strings"

	"codeberg.org/CTNOriginals/colorizer"
)

const BLANK rune = '?'

var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

type Sequence []rune

func (this Sequence) printCompare(pattern Sequence) {
	if len(pattern) == 0 {
		pattern = Sequence{'_'}
	}

	var repeat = strings.Repeat(string(pattern), (len(this)/len(pattern))-1)
	var remainder = string(pattern[:len(this)%len(pattern)])

	fmt.Printf(
		"%s%s\n%s = %t\n\n",
		strings.Join(strings.Split(string(pattern), ""), "|")+"|",
		colorizer.Dim(strings.Join(strings.Split(repeat+remainder, ""), "|")),
		strings.Join(strings.Split(string(this), ""), "|"),
		this.test(pattern),
	)
}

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

	for i, char := range this {
		if char == BLANK {
			continue
		}
		var pat = pattern[i%(len(pattern))]
		// fmt.Printf("%s:%s\n", string(char), string(pat))

		if char != pat {
			return false
		}
	}

	return true
}

func generate(seq Sequence) Sequence {
	var colors = seq.colors()
	seq.test(colors)

	seq.printCompare(colors)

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
