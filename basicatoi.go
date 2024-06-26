package piscine

func BasicAtoi(s string) int {
	arr := []rune(s)
	num := 0
	for _, y := range arr {
		num = num * 10
		num += int(y - 48)
	}
	return num
}
