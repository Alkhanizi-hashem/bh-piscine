package main

import (
	"fmt"
)

func main() {
	var arr [][]rune
	var arrx []rune
	var arry []rune
	arry = append(arry, rune(1))
	arry = append(arry, rune(1))
	arry = append(arry, rune(1))
	arrx = append(arrx, rune(1))
	arrx = append(arrx, rune(1))
	arrx = append(arrx, rune(1))
	arr = append(arr, arrx)
	arr = append(arr, arry)
	arr = append(arr, arry)
	fmt.Print(len(arr))
	fmt.Print(arr)
}
