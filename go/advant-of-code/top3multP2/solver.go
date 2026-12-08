// identify the three LEAST common IDs in the list, and return the multiplied sum.
package top3multP2

import "fmt"

func solver(arg []int) int {
	var scores = map[int]int{}

	for _, num := range arg {
		scores[num] = scores[num] + 1
	}

	var top = make([][]int, len(arg))

	for num, score := range scores {
		top[score] = append(top[score], num)
	}

	var best = make([]int, 0)

	for _, list := range top {
		if len(list) == 0 {
			continue
		}

		for _, num := range list {
			best = append(best, num)
			if len(best) >= 3 {
				goto result
			}
		}
	}

result:

	fmt.Printf("%v\n", top)
	fmt.Printf("%v\n", best)

	return best[0] * best[1] * best[2]
}
