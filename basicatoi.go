package piscine

func BasicAtoi(s string) int {
	arr := []rune(s)
	num := 0
	for _, y := range arr {
		num += int(y - 48)
		num = num * 10
	}
	num = num / 10
	if num >= 0 {
		return num
	}
	if num < 0 {
		return num * -1
	}
	return num
}
