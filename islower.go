package piscine

func IsLower(s string) bool {
	for _, x := range s {
		if x < 97 || x > 122 {
			return false
		}
	}
	return true
}
