package validanagram

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false //1
	}

contained:
	for _, achar := range s {
		//3
		var match bool
		if match, t = contains(achar, t); match {
			// 5
			continue contained
		}

		// 4
		return false
	}
	//2

	return true
}

func contains(a rune, str string) (bool, string) {
	for i, b := range str {
		//2
		if b == a {
			//4
			str = str[0:i] + str[i+1:]
			return true, str
		}
		//3
	}

	//1
	return false, str
}
