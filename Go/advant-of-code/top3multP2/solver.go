// identify the three most common IDs in the list, and return the multiplied sum.
package top3multP2

import (
	"slices"
)

func solver(arg []int) int {
	var scores = map[int]int{}
	var top = make([]int, 3)

	for _, num := range arg {
		scores[num] = scores[num] + 1

		if slices.Contains(top, num) {
			continue
		}

		for i, best := range top {
			if num == best {
				break
			}

			if scores[num] > scores[best] {
				top[i] = num
				break
			}
		}
	}

	return top[0] * top[1] * top[2]
}
