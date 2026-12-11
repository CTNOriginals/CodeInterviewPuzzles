package p1

import (
	"fmt"
	"slices"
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

func (this Sequence) removeDuplicates() Sequence {
	var seq = make(Sequence, 0)

	for _, char := range this {
		if !slices.Contains(seq, char) {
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
	var cols = seq.colors().removeDuplicates()
	var pattern = seq.colors().removeDuplicates()
	var slot = make([]int, len(pattern))
	for i := range pattern {
		slot[i] = i
	}

	for !seq.test(pattern) {
		time.Sleep(time.Millisecond * 100)
		if len(pattern) >= len(seq) {
			// if len(pattern) >= len(noBlanks)+1 {
			return pattern
		}

		fmt.Printf("slots: %v\n", slot)

		for pos := 0; pos <= len(slot); pos++ {
			if pos == len(slot) {
				slot = append(slot, 0)
				pattern = append(pattern, cols[slot[pos]])
				break
			}

			slot[pos] += 1

			if slot[pos] < len(cols) {
				pattern[pos] = cols[slot[pos]]
				break
			}

			slot[pos] = 0
			pattern[pos] = cols[slot[pos]]
		}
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

		// time.Sleep(time.Millisecond * 10)
	}

	return total
}
