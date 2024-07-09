package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	x := 0
	if order == "burger" {
		x = 15
	}
	if order == "chips" {
		x = 10
	}
	if order == "nuggets" {
		x = 12
	}
	if x == 0 {
		return 404
	} else {
		return x
	}
}
