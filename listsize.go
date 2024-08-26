package piscine

func ListSize(l *List) int {
	if l.Head == nil {
		return 0
	}
	c := 1
	for l.Head.Next != nil {
		c++
		l.Head = l.Head.Next
	}
	return c
}
