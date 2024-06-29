package piscine

func Fibonacci(index int) int {
	if index < 0 {
		return -1
	}
	if index == 0 {
		return 0
	}
	fob := []int{}
	fob = append(fob, 0)
	fob = append(fob, 1)
	fob = append(fob, 1)
	for i := 3; i < 99; i++ {
		fob = append(fob, fob[i-1]+fob[i-2])
	}

	return fob[index]
}
