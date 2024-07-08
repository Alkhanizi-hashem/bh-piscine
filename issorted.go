package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	flag := false
	for i := 0; i < len(a)-1; i++ {
		if f(a[i], a[i+1]) == 0 {
			continue
		}
		if f(a[i], a[i+1]) <= -1 {
			flag = true
		} else {
			return false
		}
	}
	return flag
}
