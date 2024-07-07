package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1]
	filename, error := os.Open(args)
	if error != nil {
		fmt.Println("error")
	} else {
		content, error1 := os.ReadFile(filename.Name())
		if error1 != nil {
			fmt.Println("error")
		} else {
			fmt.Println(content)
		}
	}
}
