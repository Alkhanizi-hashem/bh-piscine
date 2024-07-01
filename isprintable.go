package piscine

func IsPrintable(s string) bool {
	r := 0
	for _, x := range s {
		if x < 20 || x == 127 || x == 34 {
			return false
		}
		if x == 92 {
			r++
		}
	}
	if r%2 != 0 {
		return false
	}
	return true
}
