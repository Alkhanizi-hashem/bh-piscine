package piscine

func Map(f func(int) bool, a []int) []bool {
	b := make([]bool, len(a))
	for i := 0; i < len(a); i++ {
		b[i] = f(a[i])
	}
	return b
}
