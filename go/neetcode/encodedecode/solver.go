package encodedecode

import "fmt"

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

	return string(enc)
}

func (s *Solution) Decode(encoded string) []string {
	var enc = []byte(encoded)
	fmt.Printf("%v = %s\n", enc, enc)
	if len(enc) <= 1 {
		return []string{""}
	}

	var dec = []string{}
	var stream = []byte{}

	for i, char := range enc {
		if char == byte(s.Del) {
			dec = append(dec, string(stream))
			stream = []byte{}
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
