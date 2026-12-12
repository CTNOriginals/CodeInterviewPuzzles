package p1

import (
	"fmt"
	"slices"
	"strings"
)

type Buttons []Instruction
type Combination []Buttons

func (this Buttons) Combinations() Combination {
	var comb = make(Combination, 0)
	var slot = []int{0}
	var current = Buttons{this[slot[0]]}

	for len(slot) < 4 {
		comb = append(comb, slices.Clone(current))

		for pos := 0; pos <= len(slot); pos++ {
			if pos == len(slot) {
				slot = append(slot, 0)
				current = append(current, this[slot[pos]])
				break
			}

			slot[pos] += 1

			if slot[pos] < len(this) {
				current[pos] = this[slot[pos]]
				break
			}

			slot[pos] = 0
			current[pos] = this[slot[pos]]
		}
	}

	return comb
}

func stringer[T fmt.Stringer](arr []T, sep rune) string {
	var builder strings.Builder

	for i, part := range arr {
		builder.WriteString(part.String())
		if i < len(arr)-1 {
			builder.WriteRune(sep)
		}
	}

	return builder.String()
}

func (this Buttons) String() string {
	return stringer(this, ' ')
}

func (this Combination) String() string {
	return stringer(this, '\n')
}
