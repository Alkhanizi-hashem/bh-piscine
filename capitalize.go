package piscine

func Capitalize(s string) string {
	arr := []rune(s)
	for i := 0; i < len(s); i++ {
		if i == 0 && arr[i] >= 97 && arr[i] <= 122 {
			arr[i] = arr[i] - 32
		} else if i != 0 && IsAlph(string(arr[i])) && IsAlph(string(arr[i-1])) && IsUppe(string(arr[i])) {
			arr[i] = arr[i] + 32
			continue
		} else if i != 0 && IsLowe(string(arr[i])) && !IsAlph(string(arr[i-1])) {
			arr[i] = arr[i] - 32
		}
	}
	return string(arr)
}

func IsAlph(s string) bool {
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

func IsLowe(s string) bool {
	for _, x := range s {
		if x < 97 || x > 122 {
			return false
		}
	}
	return true
}

func IsUppe(s string) bool {
	for _, x := range s {
		if x < 65 || x > 90 {
			return false
		}
	}
	return true
}
