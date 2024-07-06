package piscine

func Validation(arr [][]rune, size int) bool {
	if size%3 != 0 || size == 0 {
		return false
	}
	return true
}
