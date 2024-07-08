package piscine

func AdvancedSortWordArr(a []string, f func(a, b string) int) {
	x := ""
	for i := 0; i < len(a); i++ {
		for j := i + 1; j < len(a); j++ {
			if f(a[i], a[j]) == 1 {
				x = a[j]
				a[j] = a[i]
				a[i] = x
			}
		}
	}
}
