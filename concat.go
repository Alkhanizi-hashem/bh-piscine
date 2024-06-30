package piscine

func Concat(str1 string, str2 string) string {
	var arr []rune
	for _, x := range str1 {
		arr = append(arr, x)
	}
	for _, x := range str2 {
		arr = append(arr, x)
	}
	return string(arr)
}
