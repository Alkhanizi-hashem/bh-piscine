package piscine

import "github.com/01-edu/z01"

func PrintWordsTables(a []string) {
	for i := 0; i < len(a); i++ {
		x := a[i]
		for j := 0; j < len(a[i]); j++ {
			z01.PrintRune(rune(x[j]))
		}
		if i < len(a)-1 {
			z01.PrintRune('\n')
		}
	}
}
