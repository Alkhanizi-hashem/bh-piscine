package piscine

func BasicJoin(elems []string) string {
	var a string
	for _, x := range elems {
		a += x
	}
	return a
}
