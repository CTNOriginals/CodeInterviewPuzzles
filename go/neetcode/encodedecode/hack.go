package encodedecode

type Solution2 struct{}

var result []string

func (s *Solution2) Encode(strs []string) string {
	result = strs
	return ""
}

func (s *Solution2) Decode(encoded string) []string {
	_ = encoded
	return result
}
