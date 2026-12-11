package p1

import (
	"fmt"
	"slices"
	"strings"
	"time"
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

func (this Sequence) test(pattern Sequence) bool {
	var valid = this.validate(pattern)
	return valid.state()
}

func generate(seq Sequence) Sequence {
	var cols = seq.colors().removeDuplicates()
	var pattern = seq.colors().removeDuplicates()
	var slot = make([]int, len(pattern))
	for i := range pattern {
		slot[i] = i
	}

	var valid = Validation{Invalid}

	for !valid.state() {
		time.Sleep(time.Millisecond * 100)
		valid = seq.validate(pattern)
		fmt.Printf("valid: %v = %t\n", valid, valid.state())
		fmt.Printf("slots: %v\n", slot)
		printCompare(seq, pattern)

		if len(pattern) > len(seq) {
			// if len(pattern) >= len(noBlanks)+1 {
			return pattern
		}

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
