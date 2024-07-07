package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args
	if len(args)-1 <= 0 {
		fmt.Println("File name missing")
		return
	}
	if len(args) > 2 {
		fmt.Println("Too many arguments")
		return
	}
	filename, error := os.Open(args[1])
	if error != nil {
		fmt.Println("error")
	} else {
		content, error1 := os.ReadFile(filename.Name())
		if error1 != nil {
			fmt.Println("error")
		} else {
			fmt.Println(string(content))
		}
	}
}
