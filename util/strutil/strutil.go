package strutil

import "strconv"

func Atoi(s string) int {
	if v, ok := strconv.Atoi(s); ok == nil {
		return v
	}
	panic("Invalid number: " + s)
}
