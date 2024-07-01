package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	var arr []rune
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	if n < 0 {
		arr = append(arr, '-')
		n = n * -1
	}
	if n == -9223372036854775808 {
		arr = append(arr, '9')
		n = 223372036854775808
	}
	x := n
	r := 0
	for x > 0 {
		x = x / 10
		r++
	}
	q := 1
	for i := 1; i < r; i++ {
		q = q * 10
	}
	x = 0
	for i := 1; i <= r; i++ {
		x = n / q
		n = n % q
		q = q / 10
		arr = append(arr, rune(x+48))
	}
	y := '0'
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			if arr[j] < arr[i] {
				y = arr[j]
				arr[j] = arr[i]
				arr[i] = y
			}
		}
	}
	for _, u := range arr {
		z01.PrintRune(u)
	}
}
