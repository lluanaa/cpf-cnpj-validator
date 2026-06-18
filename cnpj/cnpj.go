package cnpj

import (
	"strings"
)

func Clean(s string) string {
	return strings.NewReplacer(".", "", "/", "", "-", "").Replace(s)
}

func Validate(s string) bool {
	s = Clean(s)

	if len(s) != 14 {
		return false
	}

	if !IsNumeric(s) && !IsAlphanumeric(s) {
		return false
	}

	if s == "00000000000000" {
		return false
	}
	dv1 := calcDV(s[:12])
	dv2 := calcDV(s[:13])
	return int(s[12]-'0') == dv1 && int(s[13]-'0') == dv2
}

func IsNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func IsAlphanumeric(s string) bool {
	if len(s) != 14 {
		return false
	}

	if strings.IndexFunc(s[12:], func(r rune) bool { return r < '0' || r > '9' }) != -1 {
		return false
	}

	if strings.IndexFunc(s[:12], func(r rune) bool { return !((r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) }) != -1 {
		return false
	}

	return strings.IndexFunc(s[:12], func(r rune) bool { return (r >= 'A' && r <= 'Z') }) != -1
}

var weights = []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}

func calcDV(s string) int {
	sum := 0
	for i, r := range s {
		val := int(r - '0')
		weight := weights[i+(13-len(s))]
		sum += val * weight
	}
	rem := sum % 11
	if rem < 2 {
		return 0
	}
	return 11 - rem
}
