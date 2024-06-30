package piscine

func Index(s string, toFind string) int {
	if len(s) == 0 || len(toFind) == 0 {
		return 0
	}
	arr := []rune(s)
	arr1 := []rune(toFind)
	x := -1
	c := 1
	r := 0
	if arr[len(s)-1] == arr1[0] && len(toFind) == 1 {
		return (len(s) - 1)
	}
	for i := 0; i <= len(s)-1; i++ {
		if arr[i] == arr1[0] {
			if len(toFind) == 1 {
				return i
			}
			for j := 0; j < len(toFind); j++ {
				if arr[i+r] != arr1[j] {
					x = -1
				} else if j == 0 && arr[i] == arr1[j] {
					x = i
				} else if arr[i+r] == arr1[j] {
					c++
				}
				if c == len(toFind) {
					return x
				}
				r++
				if r == len(s)-1 {
					return 0
				}
			}
		}
	}
	return x
}
