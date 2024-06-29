package piscine

func IterativeFactorial(nb int) int {
	if nb == 0 {
		return 1
	}
	if nb < 0 || nb > 20 {
		return 0
	}
	x := nb
	for i := 1; i < nb; i++ {
		x = x * i
	}
	if nb == 9223372036854775807 {
		return 0
	}
	return x
}
