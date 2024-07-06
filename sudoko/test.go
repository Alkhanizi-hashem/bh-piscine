package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	var arr [9][9]rune
	p := 0
	flag := true
	for i := 1; i < len(args); i++ {
		x := []rune(args[i])
		for j := 0; j < 9; j++ {
			if rune(x[j]) >= 48 && rune(x[j]) <= 57 {
				for h := 0; h < 9; h++ {
					if rune(arr[h][j]) == rune(x[j]) {
						flag = false
					}
					if rune(arr[h][j]) == rune(x[j]) {
						flag = false
					}
				}

			}
			if flag {
				arr[p][j] = rune(x[j])
			}
			flag = true
		}
		p++
	}
	row, col, isEmpty := findEmptyLocation(arr)
	if !solve(arr) {
		solve(arr)
	}

	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			z01.PrintRune(rune(arr[i][j]))
			z01.PrintRune(' ')
		}
		z01.PrintRune('\n')
	}

}

func place(arr [9][9]rune, row int, colum int, number rune) bool {

	for i := 0; i < 9; i++ {
		if arr[row][i] == number {
			return false
		}
	}
	for i := 0; i < 9; i++ {
		if arr[i][colum] == number {
			return false
		}
	}
	sameRow := row - row%3
	sameCol := colum - colum%3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if arr[i+sameRow][j+sameCol] == number {
				return false
			}
		}
	}
	return true
}
func isEmpty(arr [9][9]rune) (int, int, bool) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if arr[i][j] == rune('.') {
				return i, j, true
			}
		}
	}
	return -1, -1, false
}

func solve(arr [9][9]rune) bool {
	row, colum, empty := isEmpty(arr)
	if !empty {
		return true
	}

	for n := 0; n <=9; n++ {
		if place(arr, row, colum, rune(n)) {
			arr[row][colum] = rune(n+49)

		}
	
	}
	
	return false
}
