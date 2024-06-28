package piscine

func Atoi(s string) int {
	//"12345"
	arr := []rune(s)
	num := 0
	x := 0
	r := 0
	for i, y := range arr {
		if (y < 48 || y > 57) && (y != 45 && y != 43) {
			return 0
		}
		if i != 0 && (y == 43 || y == 45) {
			return 0
		}
		if y == 45 {
			x++
		}
		if y == 43 {
			r++
		}
		if y >= 48 && y <= 57 {
			num = num * 10
			num += int(y - 48)
			
		}
	}

	if x > 1 || r > 1 {
		return 0
	}
	if x >= 1 && r >= 1 {
		return 0
	}
	if x == 1 {
		return num * -1
	}
	return num
	
}
