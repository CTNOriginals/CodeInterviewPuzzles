package encodedecode

import (
	"strings"
)

type SolutionSimple struct {
	Del string
}

func (s *SolutionSimple) Encode(strs []string) string {
	s.Del = "◘"
	strs = append([]string{""}, strs...)
	// fmt.Printf("%d: %#v\n", len(strs), strs)
	return strings.Join(strs, s.Del)
}

func (s *SolutionSimple) Decode(encoded string) []string {
	return strings.Split(encoded, s.Del)[1:]
}
