package piscine

// a into c.
// c into d.
// d into b.
// b into a.

func Enigma(a ***int, b *int, c *******int, d ****int) {
	tempc := *******c
	*******c = ***a
	tempd := ****d
	****d = tempc
	tempb := *b
	*b = tempd
	***a = tempb
}
