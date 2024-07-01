package piscine

func Join(strs []string, sep string) string {
	var a string
	for i, x := range strs {
		a += x
		if i == len(strs)-1 {
			break
		}
		a += sep
	}
	return a
}
