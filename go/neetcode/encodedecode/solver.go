package encodedecode

import (
	"fmt"
)

type Solution struct {
	Del rune
}

func (s *Solution) Encode(strs []string) string {
	var enc = []rune{}

	for i, str := range strs {
		enc = append(enc, []rune(str)...)

		if i < len(strs)-1 {
			enc = append(enc, s.Del)
		}
	}

	// return fmt.Sprintf("%d%s%s", len(strs), string(s.Del), string(enc))
	return string(enc)
}

func (s *Solution) Decode(encoded string) []string {
	var enc = []rune(encoded)
	fmt.Printf("%v = %s\n", enc, string(enc))

	var dec = []string{}
	var stream = []rune{}

	for i, char := range enc {
		if char == rune(s.Del) {
			dec = append(dec, string(stream))
			stream = []rune{}
			continue
		}

		if i == len(encoded)-1 {
			dec = append(dec, string(stream)+string(encoded[i]))
			break
		}

		stream = append(stream, char)
	}

	return dec
}
