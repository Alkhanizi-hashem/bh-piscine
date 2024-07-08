package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	c := 0
	for i := 0; i < len(a)-1; i++ {
		c += f(a[i], a[i+1])
	}
	if c >= 0 {
		return true
	} else {
		return false
	}
}

func f(a, b int) int {
	if a > b {
		return 1
	}
	if a == b {
		return 0
	} else {
		return -1
	}
}
