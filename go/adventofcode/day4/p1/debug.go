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

	var valid = this.validate(pattern)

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
			var str = colorizer.Green(string(pc))
			if valid[i%len(pattern)] == Valid {
				if i < len(pattern) {
					str = colorizer.Bold(colorizer.Underline(str))
				}
				str = colorizer.Green(str)
			}
			pat.WriteString(str)
		case BLANK:
			pat.WriteString(colorizer.Dim(colorizer.Green(string(pc))))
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
		"%s\n%s\n\n",
		pat.String(),
		seq.String(),
	)
	// fmt.Printf(
	// 	"%s",
	// 	pat.String(),
	// )
}
