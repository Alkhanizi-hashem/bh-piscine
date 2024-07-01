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
			if args[j][0] < args[i][0] || args[j][0] == args[i][0] && args[j][1] < args[i][1] {
				x = args[i]
				args[i] = args[j]
				args[j] = x
			}
		}
	}
	for i := 1; i < len(args); i++ {
		for j := 0; j < len(args[i]); j++ {
			z01.PrintRune(rune(args[i][j]))
		}
		z01.PrintRune('\n')
	}
}
