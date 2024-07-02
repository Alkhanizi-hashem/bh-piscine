package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	x := 'a'
	n := 0
	if len(args) > 1 {
		for i := 1; i < len(args); i++ {
			n = 0
			if args[i] == "--upper" {
				x = 'A'
				continue
			}
			for j := 0; j < len(args[i]); j++ {
				n = Ato(args[i])
				if n <= 0 || n > 27 {
					z01.PrintRune(' ')
					continue
				} else if j == len(args[i])-1 {
					z01.PrintRune(x + rune(n) - 1)
				}
			}
		}
	}
	z01.PrintRune('\n')
}

func Ato(s string) int {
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
