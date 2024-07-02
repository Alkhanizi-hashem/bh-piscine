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
				if rune(args[i][j]) >= 49 && rune(args[i][j]) <= 57 {
					n *= 10
					n += int(args[i][j] - 48)
				}
				if n <= 0 || n > 27 || rune(args[i][j]) < 49 || rune(args[i][j]) > 57 {
					z01.PrintRune(' ')
					continue
				}
				if args[i] == "20" {
					z01.PrintRune(19 + x)
				}
				if j == len(args[i])-1 {
					z01.PrintRune(x + rune(n) - 1)
				}
			}
		}

		z01.PrintRune('\n')
	}
}
