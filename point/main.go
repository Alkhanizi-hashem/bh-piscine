package main

import (
	"github.com/01-edu/z01"
)

func setPoint(ptr *xy) {
	ptr.x = 42
	ptr.y = 21
}

type xy struct {
	x int
	y int
}

func main() {
	points := &xy{}
	setPoint(points)
	setPoint(points)
	d := []rune{'x', ' ', '=', ' ', ',', ' ', 'y', ' ', '=', ' ', '\n'}
	for i := 0; i < 11; i++ {
		z01.PrintRune(d[i])
		if i == 3 {
			intorune(points.x)
		}
		if i == 9 {
			intorune(points.y)
		}
	}
}

func intorune(r int) {
	if r < 0 {
		z01.PrintRune('-')
		check(r * -1)
	}
	check(r)
}

func check(q int) {
	c := '0'
	for i := 1; i <= q%10; i++ {
		c++
	}
	if q/10 != 0 {
		check(q / 10)
	}
	z01.PrintRune(c)
	return
}
