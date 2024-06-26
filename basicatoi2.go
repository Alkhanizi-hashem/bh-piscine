package piscine

func BasicAtoi2(s string) int {
	arr := []rune(s)
	num := 0
	for _, y := range arr {
		if y < 48 || y > 57 {
			return 0
		}
		num = num * 10
		num += int(y - 48)
	}
	return num
}
