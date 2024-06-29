package piscine

func Sqrt(nb int) int {
	x := 0
	for i := 1; i < 99; i++ {
		if i*i == nb {
			x = i
		}
	}
	return x
}
