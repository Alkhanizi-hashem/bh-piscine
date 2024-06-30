package piscine

func IsPrintable(s string) bool {
	for _, x := range s {
		if x < 20 || x == 127 || x == 92 || x == 34 {
			return false
		}
	}
	return true
}
