package piscine

func JumpOver(str string) string {
	if len(str) < 2 {
		return "\n"
	}
	s := ""
	for i := 2; i < len(str); i = i + 3 {
		s += string(str[i])
	}
	s += "\n"
	return s
}
