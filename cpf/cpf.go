package cpf

import "strings"

var (
	firstDigitWeights  = []int{10, 9, 8, 7, 6, 5, 4, 3, 2}
	secondDigitWeights = []int{11, 10, 9, 8, 7, 6, 5, 4, 3, 2}
)

func Clean(s string) string {
	return strings.NewReplacer(".", "", "-", "").Replace(s)
}

func Validate(s string) bool {
	s = Clean(s)

	if len(s) != 11 {
		return false
	}

	if s == strings.Repeat(string(s[0]), 11) {
		return false
	}

	dv1 := calcDV(s[:9], firstDigitWeights)
	dv2 := calcDV(s[:10], secondDigitWeights)
	return int(s[9]-'0') == dv1 && int(s[10]-'0') == dv2
}

func calcDV(s string, weights []int) int {
	sum := 0
	for i, r := range s {
		sum += int(r-'0') * weights[i]
	}
	rem := sum % 11

	if rem < 2 {
		return 0
	}
	return 11 - rem
}
