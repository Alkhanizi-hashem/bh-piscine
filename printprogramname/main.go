package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	x := string(args[0])
	var arr []rune
	for i := len(x) - 1; i >= 0; i-- {
		if x[i] == '/' {
			break
		}
		arr = append(arr, rune(x[i]))
	}
	for i := len(arr) - 1; i >= 0; i-- {
		z01.PrintRune(arr[i])
	}
	z01.PrintRune('\n')
}
