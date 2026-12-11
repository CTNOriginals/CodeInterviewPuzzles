package p1

import (
	"slices"
	"strings"
)

const BLANK rune = '?'

var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

type State int

const (
	Invalid State = iota - 1
	Either
	Valid
)

type Validation []State

func (this Validation) asBool() []bool {
	var states = make([]bool, len(this))

	for i, state := range this {
		if state == Invalid {
			states[i] = false
		} else {
			states[i] = true
		}
	}

	return states
}

func (this Validation) state() bool {
	return !slices.Contains(this, Invalid)
}

func (this Validation) setAll(val State) Validation {
	var valid = make(Validation, len(this))

	for i := range this {
		valid[i] = val
	}

	return valid
}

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

func (this Sequence) validate(pattern Sequence) Validation {
	var valid = make(Validation, len(pattern))

	if len(this.colors()) == 0 {
		return valid.setAll(Valid)
	}

	for i, char := range this {
		var mod = i % (len(pattern))

		if valid[mod] == Invalid {
			continue
		}

		if char == BLANK {
			valid[mod] = Either
			continue
		}

		var pat = pattern[mod]

		if char == pat {
			valid[mod] = Valid
		} else {
			valid[mod] = Invalid
		}
	}

	return valid
}

func Generate(seq Sequence) Sequence {
	var cols = seq.colors().removeDuplicates()
	// var pattern = Sequence{cols[0]}
	// var slot = []int{0}

	var pattern = make(Sequence, len(cols))
	var slot = make([]int, len(cols))
	for i := range cols {
		slot[i] = 0
		pattern[i] = cols[0]
	}

	var valid = Validation{Invalid}
	var cycles = 0

	for ; !valid.state(); cycles++ {
		// time.Sleep(time.Millisecond * 10)
		valid = seq.validate(pattern)
		if valid.state() {
			break
		}
		// fmt.Printf("valid: %v = %t\n", valid, valid.state())
		// fmt.Printf("slots: %v\n", slot)
		// printCompare(seq, pattern)

		if len(pattern) >= len(seq) {
			// if len(pattern) >= len(noBlanks)+1 {
			break
		}

		for pos := 0; pos <= len(slot); pos++ {
			if pos == len(slot) {
				slot = append(slot, 0)
				pattern = append(pattern, cols[slot[pos]])
				break
			}

			if valid[pos] == Valid {
				continue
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

	// fmt.Printf("Pattern found in %d cycles:\n", cycles)
	// printCompare(seq, pattern)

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

		var pat = Generate(seq)
		total += len(pat)

		// time.Sleep(time.Millisecond * 10)
	}

	return total
}
