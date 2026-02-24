package validpalendrome

func isPalindrome(s string) bool {
	s = sanitize(s)

	var cutoff = int(float64(len(s) / 2))
	var a = s[:cutoff]
	var b = s[cutoff+(len(s)%2):]

	for i := range a {
		var r = len(a) - 1 - i

		if a[i] != b[r] {
			return false
		}
	}

	return true
}

func sanitize(s string) string {
	var str = []rune{}

	for _, char := range s {
		if inRange(char, '0', '9') || inRange(char, 'a', 'z') {
			str = append(str, char)
		} else if inRange(char, 'A', 'Z') {
			str = append(str, char+32)
		}
	}

	return string(str)
}

func inRange(r rune, min rune, max rune) bool {
	return r >= min && r <= max
}
