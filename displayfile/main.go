package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args
	if len(args)-1 <= 0 {
		fmt.Print("File name missing")
		return
	}
	if len(args) > 2 {
		fmt.Print("Too many arguments")
		return
	}
	filename, error := os.Open(args[1])
	if error != nil {
		fmt.Print("error")
	} else {
		content, error1 := os.ReadFile(filename.Name())
		if error1 != nil {
			fmt.Print("error")
		} else {
			fmt.Print(string(content))
		}
	}
}
