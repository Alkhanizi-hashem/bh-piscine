package piscine

func SortWordArr(a []string) {
	x := ""
	for i := 0; i < len(a); i++ {
		for j := i + 1; j < len(a); j++ {
			if rune(a[j][0]) < rune(a[i][0]) {
				x = a[j]
				a[j] = a[i]
				a[i] = x
			}
		}
	}
}
