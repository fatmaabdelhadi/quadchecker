package main

import (
	"strings"
)

func QuadD(x, y int) string {
	var b strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 && j == 0 {
				b.WriteString("A")
			} else if i == 0 && j == x-1 {
				b.WriteString("C")
			} else if i == y-1 && j == 0 {
				b.WriteString("A")
			} else if i == y-1 && j == x-1 {
				b.WriteString("C")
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
// 	x, _ := strconv.Atoi(os.Args[1])
// 	y, _ := strconv.Atoi(os.Args[2])
// 	fmt.Print(QuadD(x, y))
// }
