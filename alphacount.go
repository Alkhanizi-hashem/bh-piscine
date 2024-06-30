package piscine

func AlphaCount(s string) int {
	arr := []rune(s)
	x := 0
	for i := 0; i < len(s); i++ {
		if (arr[i] >= 97 && arr[i] <= 122) || (arr[i] >= 65 && arr[i] <= 90) {
			x++
		}
	}
	return x
}
