package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	for i := 48; i <= 57; i++ {
		for j := 48; j <= 57; j++ {
			for h := 48; h <= 57; h++ {
				a := i < j && j < h
				if a {
					if i == 55 {
						z01.PrintRune(rune(i))
						z01.PrintRune(rune(j))
						z01.PrintRune(rune(h))
						break
					}
					z01.PrintRune(rune(i))
					z01.PrintRune(rune(j))
					z01.PrintRune(rune(h))
					z01.PrintRune(',')
					z01.PrintRune(' ')

				}
			}
		}
	}
  z01.PrintRune('\n')
}
