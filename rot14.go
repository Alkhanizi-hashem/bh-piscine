package piscine

func Rot14(s string) string {
	arr := []rune(s)
	a := ""
	for _, x := range arr {
		if x >= 65 && x <= 90 {
			if x < 'M' {
				a += string(x + 14)
			} else {
				a += string(x - 12)
			}
		}

		if x >= 97 && x <= 122 {
			if x < 'm' {
				a += string(x + 14)
			} else {
				a += string(x - 12)
			}
		}
		if (x < 97 || x > 122 )&& (x < 65 || x > 90) {
			a += string(x)
		}
	}
	return a
}
