package piscine

func MakeRange(min, max int) []int {
	if max <= min {
		return nil
	}
	arr := make([]int, max-min)
	x := 0
	for i := min; i < max; i++ {
		arr[x] = i
		x++
	}
	return arr
}
