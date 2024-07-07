package main

import "fmt"

func setPoint(ptr *xy) {
	ptr.x = 42
	ptr.y = 21
}

type xy struct {
	x int
	y int
}

func main() {
	points := &xy{}
	setPoint(points)
	setPoint(points)
	fmt.Printf("x = %d, y = %d\n", points.x, points.y)
}
