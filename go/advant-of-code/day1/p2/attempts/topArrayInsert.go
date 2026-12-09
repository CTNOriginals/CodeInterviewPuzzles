// identify the three LEAST common IDs in the list, and return the multiplied sum.
package top3multP2_attempts

import (
	"fmt"
	"slices"
)

func solver(arg []int) int {
	var scores = map[int]int{}

	for _, num := range arg {
		scores[num] = scores[num] + 1
	}

	var top = make([]int, 3)
	for num, score := range scores {
		if slices.Contains(top, num) {
			continue
		}

		for i, best := range top {
			var count = scores[best]

			if best == 0 || count > score {
				var tail = top[i:]
				top = append(top[:i], num)
				top = append(top, tail...)
				top = top[:3]
				break
			}
		}
	}

	// fmt.Printf("%d:%d:%d\n", top[0], top[1], top[2])
	fmt.Printf("%v\n", top)

	return top[0] * top[1] * top[2]
}
