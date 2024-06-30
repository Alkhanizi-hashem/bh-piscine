package piscine

func IsAlpha(s string) bool {
	r := 0
	for _, x := range s {
		if (x >= 97 && x <= 122) || (x >= 65 && x <= 90) || (x >= 48 && x <= 57) {
			continue
		}
		r++
	}
	if r >= 1 {
		return false
	}
	return true
}
