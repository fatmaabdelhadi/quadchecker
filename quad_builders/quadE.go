package main

import (
	"strings"
)

func QuadE(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}

	var b strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 && j == 0 {
				b.WriteString("A")
			} else if i == 0 && j == x-1 {
				b.WriteString("C")
			} else if i == y-1 && j == 0 {
				b.WriteString("C")
			} else if i == y-1 && j == x-1 {
				b.WriteString("A")
			} else if i == 0 || i == y-1 || j == 0 || j == x-1 {
				b.WriteString("B")
			} else {
				b.WriteString(" ")
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// func main() {
// 	if len(os.Args) != 3 {
// 		return
// 	}
// 	x, err1 := strconv.Atoi(os.Args[1])
// 	y, err2 := strconv.Atoi(os.Args[2])
// 	if err1 != nil || err2 != nil {
// 		return
// 	}
// 	fmt.Print(QuadE(x, y))
// }
