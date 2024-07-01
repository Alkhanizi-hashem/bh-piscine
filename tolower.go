package piscine

func ToLower(s string) string {
	arr := []rune(s)
	for i := 0; i < len(s); i++ {
		if s[i] >= 65 && s[i] <= 90 {
			arr[i] = arr[i] + 32
		}
	}
	return string(arr)
}
