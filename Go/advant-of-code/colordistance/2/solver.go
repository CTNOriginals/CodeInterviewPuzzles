package p2

import (
	"fmt"
)

type Waypoint int

const (
	Red Waypoint = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

const MAX = Violet

func (this Waypoint) distance(target Waypoint) int {
	var a = int(this)
	var b = int(target)
	var dist int

	switch {
	case a == b:
		dist = 6
	case a < b:
		dist = b - a
	case a > b:
		dist = 6 - a + b
	}

	return dist
}

var chars = map[rune]Waypoint{
	'r': Red,
	'o': Orange,
	'y': Yellow,
	'g': Green,
	'b': Blue,
	'v': Violet,
}

// Gets the index of the furthest next step
func getLongest(orig Waypoint, seq []rune) int {
	var best = 0
	var score = 0

	for i, char := range seq {
		var way = chars[char]
		var dist = orig.distance(way)

		if dist > score {
			best = i
			score = dist

			if score == int(MAX) {
				break
			}
		}
	}

	return best
}

func rearrange(seq []rune) string {
	for i := 0; i < len(seq); i++ {
		var char = rune(seq[i])
		var orig = chars[char]
		var far = getLongest(orig, seq[i+1:])

		if i < len(seq)-1 {
			fmt.Printf("%d:%s -> %d:%s\n", i+1, string(seq[i+1]), far, string(seq[far]))
		}

		// 0 means there was nothing better
		// 1 means its the next, which is already in position
		if far < 1 {
			continue
		}

		var tail = seq[:i-1]
		seq = append(seq[i:], seq[far])
		seq = append(seq, tail...)

		// splice out the moved char
		seq = append(seq[far-1:], seq[:far]...)
	}

	return string(seq)
}

func solver(sequence string) int {
	var total = 0

	sequence = "r" + sequence

	sequence = rearrange([]rune(sequence))
	fmt.Printf("far: %s\n", sequence)

	for i := 1; i < len(sequence); i++ {
		var char = rune(sequence[i])

		var prev = rune(sequence[i-1])
		var from = chars[prev]
		var to = chars[char]

		total += from.distance(to)
		// fmt.Printf("%s:%d -> %s:%d = %d\n", string(prev), int(from), string(char), int(to), from.distance(to))
	}

	return total
}
