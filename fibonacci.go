package piscine

func Fibonacci(index int) int {
	if index < 0 {
		return -1
	}
	if index == 0 {
		return 0
	}
	x := index
	index = index - 1
	for i := x; i < 0; i-- {
		index += x - 1
		x--
	}
	return index
}
