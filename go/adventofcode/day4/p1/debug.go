package p1

import (
	"fmt"
	"strings"

	"codeberg.org/CTNOriginals/colorizer"
)

func printCompare(this Sequence, pattern Sequence) {
	if len(pattern) == 0 {
		pattern = Sequence{'_'}
	}

	var seq strings.Builder
	var pat strings.Builder

	for i, sc := range this {
		var patI = i % len(pattern)
		var pc = pattern[patI]
		if sc == BLANK {
			seq.WriteString(colorizer.Dim(string(sc)))
		} else {
			seq.WriteRune(sc)
		}
		seq.WriteRune(' ')

		switch sc {
		case pc:
			pat.WriteString(colorizer.Green(string(pc)))
		case BLANK:
			if i < len(pattern) {
				pat.WriteRune(pc)
			} else {
				pat.WriteString(colorizer.Dim(string(pc)))
			}
		default:
			pat.WriteString(colorizer.Red(string(pc)))
		}

		if patI == len(pattern)-1 {
			pat.WriteRune('|')
		} else {
			pat.WriteRune(' ')
		}
	}

	fmt.Printf(
		"%s\n%s = %t\n\n",
		pat.String(),
		seq.String(),
		this.test(pattern),
	)
}
