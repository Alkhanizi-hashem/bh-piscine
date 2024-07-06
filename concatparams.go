package piscine

func ConcatParams(args []string) string {
	var s string
	for i := 1; i < len(args); i++ {
		s += args[i]
		s += "\n"
	}
	return s
}
