package colordistance

import "fmt"

type Waypoint int

const (
	Red Waypoint = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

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

func solver(sequence string) int {
	var total = 0

	sequence = "r" + sequence

	for i := 1; i < len(sequence); i++ {
		var char = rune(sequence[i])

		var prev = rune(sequence[i-1])
		var from = chars[prev]
		var to = chars[char]

		total += from.distance(to)
		fmt.Printf("%s:%d -> %s:%d = %d\n", string(prev), int(from), string(char), int(to), from.distance(to))
	}

	return total
}
