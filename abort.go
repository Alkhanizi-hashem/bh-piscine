package piscine

func Abort(a, b, c, d, e int) int {
	arr := []int{a, b, c, d, e}
	x := 0
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			if arr[j] < arr[i] {
				x = arr[j]
				arr[j] = arr[i]
				arr[i] = x
			}
		}
	}
	return arr[2]
}
