package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	s := SplitWhiteSpace(str)
	m := make(map[string]int, len(s))
	spcount := 0
	for i := 0; i < len(str); i++ {
		if i+1 == len(str)-1 {
			return m
		}
		if str[i] == ' ' && str[i+1] == ' ' {
			spcount++
		}
	}
	if spcount > 0 {
		m[""] = spcount
	}
	for i := 0; i < len(s); i++ {
		if m[s[i]] >= 1 {
			m[s[i]]++
			continue
		}
		m[s[i]] = 1
	}
	return m
}

func SplitWhiteSpace(s string) []string {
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
