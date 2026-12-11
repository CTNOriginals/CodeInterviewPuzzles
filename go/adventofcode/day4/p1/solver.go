package p1

import (
	"strings"
	"time"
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
	var pattern = Sequence{noBlanks[0]}
	var slot = []int{0}
	var pos = 0

	for !seq.test(pattern) {
		// time.Sleep(time.Millisecond * 1)
		if len(pattern) >= len(seq) {
			break
		}

		slot[pos] += 1

		if slot[pos] >= len(noBlanks) {
			slot[pos] = 0
			pattern[pos] = noBlanks[slot[pos]]
			pos += 1

			if pos >= len(pattern) {
				slot = append(slot, 0)
				pattern = append(pattern, noBlanks[0])
				pos = 0
			}
			continue
		}

		pattern[pos] = noBlanks[slot[pos]]
		pos = 0
	}

	return pattern
}

func Solve(input string) int {
	var lines = strings.Split(input, "\n")
	var total = 0

	for _, line := range lines {
		var seq = Sequence(line)
		if len(seq.colors()) < 2 {
			total += 1
			continue
		}

		var pat = generate([]rune(line))
		total += len(pat)

		time.Sleep(time.Millisecond * 10)
	}

	return total
}
