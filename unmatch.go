package piscine

func Unmatch(a []int) int {
	c := 0
	for i := 0; i < len(a); i++ {
		x := a[i]
		c = 0
		for j := 0; j < len(a); j++ {
			if x == a[j] {
				c++
			}
		}
		if c%2 != 0 {
			return x
		}
	}
	return -1
}
