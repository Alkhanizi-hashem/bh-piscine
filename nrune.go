package piscine

func NRune(s string, n int) rune {
	if n <= 0 || n > len(s) {
		return 0
	}
	if n == len(s) {
		return LastRune(s)
	}
	arr := []rune(s)
	return arr[n-1]
}
