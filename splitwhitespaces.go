package piscine

func SplitWhiteSpaces(s string) []string {
	var arr []string
	a := ""
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			if a != "" {
				arr = append(arr, a)
			}
			a = ""
			continue
		}
		a += string(s[i])
	}
	arr = append(arr, a)
	return arr
}
