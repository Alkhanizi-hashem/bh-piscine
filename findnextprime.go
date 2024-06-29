package piscine

func FindNextPrime(nb int) int {
	if IsPrime(nb) {
		return nb
	}
	x := nb
	x++
	return FindNextPrime(x)
}
