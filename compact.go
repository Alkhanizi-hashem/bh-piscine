package piscine

func Compact(ptr *[]string) int {
	q := 0
	arr := []string{}
	for _, x := range *ptr {
		if x != "" {
			q++
			arr = append(arr, x)
		}
	}
	*ptr = arr
	return q
}
