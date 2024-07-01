package piscine

func TrimAtoi(s string) int {
	arr := []rune(s)
	q := 0
	c := 0
	intt := 0
	for i, x := range arr {
		if x >= 48 && x <= 57 {
			if intt == 0 {
				q = i
			}
			intt = intt * 10
			intt += int(x - 48)
		}
		if x == 45 {
			c = i
		}
	}
	if c < q && c != 0 && q != 0 {
		intt = intt * -1
	}
	return intt
}
