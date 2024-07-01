package piscine

func ToUpper(s string) string {
	arr := []rune(s)
	for i := 0; i < len(s); i++ {
		if s[i] >= 97 && s[i] <= 122 {
			arr[i] = arr[i] - 32
		}
	}
	return string(arr)
}
