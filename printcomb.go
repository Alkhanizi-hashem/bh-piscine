package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	for i := '0'; i <= '9'; i++ {
		for j := '0'; j <= '9'; j++ {
			for h := '0'; h <= '9'; h++ {
				a := i < j && j < h
				if a {
					if i == '7' {
						z01.PrintRune(i)
						z01.PrintRune(j)
						z01.PrintRune(h)
						break
					}
					z01.PrintRune(i)
					z01.PrintRune(j)
					z01.PrintRune(h)
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
			}
		}
	}
  z01.PrintRune('\n')
}
