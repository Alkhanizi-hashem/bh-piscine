package piscine

func IsNumeric(s string) bool {
	for _, x := range s {
		if x < 48 || x > 57 {
			return false
		}
	}
	return true
}
