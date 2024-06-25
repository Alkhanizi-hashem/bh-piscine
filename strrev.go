package piscine

func StrRev(s string) string {
	arr := []rune(s)
	var arr1 []rune
	
	for i := len(s) - 1; i >= 0; i-- {
		arr1 = append(arr1, arr[i])
	}
	return string(arr1)
}
