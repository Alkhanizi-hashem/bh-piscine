package piscine

func ListLast(l *List) interface{} {
	if l.Head == nil {
		return nil
	}
	temp := l.Head
	a := temp.Data
	for temp.Next != nil {
		temp = temp.Next
		a = temp.Data
	}
	return a
}
