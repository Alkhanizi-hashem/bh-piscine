package piscine

func CollatzCountdown(start int) int {
	if start <= 0 {
		return -1
	}
	x := 0
	for start != 1 {
		if start%2 == 0 {
			start = start / 2
			x++
		} else {
			start = 3*start + 1
			x++
		}
	}
	return x
}
