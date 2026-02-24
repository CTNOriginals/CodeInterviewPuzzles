package groupanagrams

import "fmt"

func groupAnagrams(strs []string) [][]string {
	var m = map[int]int{}
	var list = [][]string{}

	for _, str := range strs {
		var val = len(str) + stringVal(str)
		var indx, exists = m[val]

		if exists {
			list[indx] = append(list[indx], str)
			continue
		}

		indx = len(list)
		list = append(list, []string{str})
		m[val] = indx
	}

	for k, v := range m {
		fmt.Printf("%d: %d = %v\n", k, v, list[v])
	}

	return list
}

func stringVal(b string) int {
	var sum = 0

	for _, num := range b {
		var val = int(num)
		sum += val * (val - 96)
	}

	return sum
}
