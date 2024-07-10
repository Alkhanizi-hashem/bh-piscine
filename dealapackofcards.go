package piscine

import (
	"fmt"
)

func DealAPackOfCards(deck []int) {
	a := 0
	for i := 1; i <= 4; i++ {
		fmt.Println("Player", i, ":", deck[a], ",", deck[a+1], ",", deck[a+2])
		a += 3
	}
}
