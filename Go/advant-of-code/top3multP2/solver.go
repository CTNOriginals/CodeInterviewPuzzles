// identify the three LEAST common IDs in the list, and return the multiplied sum.
package top3multP2

func solver(arg []int) int {
	var scores = map[int]int{}

	for _, num := range arg {
		scores[num] = scores[num] + 1
	}

	return 0
}
