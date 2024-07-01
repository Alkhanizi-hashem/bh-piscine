package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	x := ""
	for i := 1; i < len(args); i++ {
		for j := i + 1; j < len(args); j++ {
			if args[j][0] < args[i][0] {
				x = args[i]
				args[i] = args[j]
				args[j] = x
			}
		}
	}
	for h := 1; h < len(args); h++ {
		c := args[h]
		z01.PrintRune(rune(c[0]))
		z01.PrintRune('\n')
	}
}
