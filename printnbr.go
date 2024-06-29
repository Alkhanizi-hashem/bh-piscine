package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	if n < 0 {
		z01.PrintRune('-')
		n = n * -1
	}
	x := n
	r := 0
	for x > 0 {
		x = x / 10
		r++
	}
	q := 1
	for i := 1; i < r; i++ {
		q = q * 10
	}
	p := 0
	if r > 17 {
		p = n % q
	}
	x = 0
	for i := 1; i <= r; i++ {
		x = n / q
		n = n % q
		q = q / 10
		z01.PrintRune(rune(x + 48))
	}
	if r > 17 {
		z01.PrintRune(rune(p + 48))
	}
}
