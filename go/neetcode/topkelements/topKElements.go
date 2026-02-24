package topkelements

import "fmt"

type MFreq = map[int]int

func topKFrequent(nums []int, k int) []int {
	var freqMap = MFreq{}

	for _, num := range nums {
		mapInc(freqMap, num)
	}

	fmt.Printf("%v\n", freqMap)

	// var sorted = []int{}

	// // for
	// for num, freq := range freqMap {

	// }

	return []int{}
}

func mapInc(m MFreq, num int) {
	var freq, exists = m[num]

	if !exists {
		m[num] = 1
		return
	}

	m[num] = freq + 1
}
