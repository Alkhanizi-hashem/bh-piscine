package piscine

func Capitalize(s string) string {
	arr := []rune(s)
	for i := 0; i < len(s); i++ {
		if i == 0 && arr[i] >= 97 && arr[i] <= 122 {
			arr[i] = arr[i] - 32
		} else if i != 0 && IsAlpha(string(arr[i])) && IsAlpha(string(arr[i-1])) {
			continue
		} else if i != 0 && IsLower(string(arr[i])) && !IsAlpha(string(arr[i-1])) {
			arr[i] = arr[i] - 32
		}
	}
	return string(arr)
}
