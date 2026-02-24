package projects

import "fmt"

func TestSubstring() {
	var tests = [][3]string{
		{"sadbutsad", "sad"},
		{"leetcode", "leeto"},
		{"foobar", "oba"},
		{"mississippi", "issip"},
		{"mississippi", "ippi"},
		{"abbbbbaabbaabaabbbaaaaabbabbbabbbbbaababaabbaabbbbbababaababbbbaaabbbbabaabaaaabbbbabbbaabbbaabbaaabaabaaaaaaaa", "abbbaababbbabbbabbbbbabaaaaaaabaabaabbbbaabab"},
	}

	for _, test := range tests {
		// fmt.Printf("%s", test[0])
		// fmt.Printf("%s (%s): %+v\n", test[0], test[1], findAllIndexesOf([]rune(test[0]), rune(test[1][0])))
		fmt.Printf("%s (%s): %d\n", test[0], test[1], strStr(test[0], test[1]))
	}
}

func If[T any](cond bool, a T, b T) T {
	if cond {
		return a
	}

	return b
}

func isSub(str []rune, sub []rune, start int) bool {
	for i := 1; i < len(sub); i++ {
		if i+start >= len(str) || str[i+start] != sub[i] {
			return false
		}
	}

	return true
}

func strStr(haystack string, needle string) (start int) {
	var str = []rune(haystack)
	var sub = []rune(needle)

	for i := 0; i < len(str); i++ {
		var char = str[i]

		if char != sub[0] {
			continue
		}

		if isSub(str, sub, i) {
			return i
		}
	}

	return -1
}

// func findAllIndexesOf(str []rune, target rune) (indexes []int) {
// 	for i, char := range str {
// 		if char == target {
// 			indexes = append(indexes, i)
// 		}
// 	}

// 	return indexes
// }

// func strStr(haystack string, needle string) (start int) {
// 	var str = []rune(haystack)
// 	var sub = []rune(needle)
// 	var starts = findAllIndexesOf(str, sub[0])

// 	for _, i := range starts {
// 		if i+len(sub) > len(str) {
// 			continue
// 		}

// 		if string(str[i:i+len(sub)]) == needle {
// 			return i
// 		}
// 	}

// 	return -1
// }

// func strStr(haystack string, needle string) (start int) {
// 	start = -1

// 	var str = []rune(haystack)
// 	var sub = []rune(needle)
// 	var place = 0

// 	for i := 0; i < len(str); i++ {
// 		var char = str[i]

// 		fmt.Printf("%s == %s = %t\n", string(char), string(sub[place]), char == sub[place])

// 		if place > 0 && char != sub[place] {
// 			place = 0
// 			start = -1
// 		}

// 		if char == sub[place] {
// 			place++

// 			if start == -1 {
// 				start = i
// 			}
// 		}

// 		if place >= len(sub) {
// 			return start
// 		}

// 	}

// 	return -1
// }
