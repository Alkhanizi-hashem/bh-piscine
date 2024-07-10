package piscine

func ShoppingListSort(slice []string) []string {
	x := ""
	for i := 0; i < len(slice); i++ {
		for j := i + 1; j < len(slice); j++ {
			if len(slice[j]) < len(slice[i]) {
				x = slice[j]
				slice[j] = slice[i]
				slice[i] = x
			}
		}
	}
	return slice
}
