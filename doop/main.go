package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	args := os.Args
	if len(args) != 4 {
		return
	}
	a, error := strconv.Atoi(args[1])
	b, error1 := strconv.Atoi(args[3])
	if error != nil || error1 != nil {
		return
	}
	if args[2] == "+" || args[2] == "-" || args[2] == "*" || args[2] == "/" || args[2] == "%" {
		if a == 9223372036854775807 || b == 9223372036854775807 || a == -9223372036854775807 || b == -9223372036854775807 {
			return
		}

		if args[2] == "+" {
			fmt.Println(a + b)
			return
		}
		if args[2] == "*" {
			fmt.Println(a * b)
			return
		}
		if args[2] == "-" {
			fmt.Println(a - b)
			return
		}
		if args[2] == "/" {
			if b == 0 {
				fmt.Println("No division by 0")
				return
			}
			fmt.Println(a / b)
			return
		}
		if args[2] == "%" {
			if b == 0 {
				fmt.Println("No modulo by 0")
				return
			}
			fmt.Println(a % b)
			return
		}
	}
}
