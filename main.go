package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func QuadA(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if (row == 1 || row == y) && (col == 1 || col == x) {
				result.WriteString("o")
			} else if row == 1 || row == y {
				result.WriteString("-")
			} else if col == 1 || col == x {
				result.WriteString("|")
			} else {
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func QuadB(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if row == 1 && col == 1 {
				result.WriteString("/")
			} else if row == 1 && col == x {
				result.WriteString("\\")
			} else if row == y && col == 1 {
				result.WriteString("\\")
			} else if row == y && col == x {
				result.WriteString("/")
			} else if row == 1 || row == y || col == 1 || col == x {
				result.WriteString("*")
			} else {
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func QuadC(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if row == 1 && (col == 1 || col == x) {
				result.WriteString("A")
			} else if row == y && (col == 1 || col == x) {
				result.WriteString("C")
			} else if row == 1 || row == y {
				result.WriteString("B")
			} else if col == 1 || col == x {
				result.WriteString("B")
			} else {
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func QuadD(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if (row == 1 || row == y) && col == 1 {
				result.WriteString("A")
			} else if (row == 1 || row == y) && col == x {
				result.WriteString("C")
			} else if row == 1 || row == y {
				result.WriteString("B")
			} else if col == 1 || col == x {
				result.WriteString("B")
			} else {
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func QuadE(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if row == 1 && col == 1 {
				result.WriteString("A")
			} else if row == 1 && col == x {
				result.WriteString("C")
			} else if row == y && col == 1 {
				result.WriteString("C")
			} else if row == y && col == x {
				result.WriteString("A")
			} else if row == 1 || row == y || col == 1 || col == x {
				result.WriteString("B")
			} else {
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func main() {
	input := readInput()
	width, height := getDimensions(input)

	results := []string{}

	if input == QuadA(width, height) {
		results = append(results, fmt.Sprintf("[quadA] [%d] [%d]", width, height))
	}
	if input == QuadB(width, height) {
		results = append(results, fmt.Sprintf("[quadB] [%d] [%d]", width, height))
	}
	if input == QuadC(width, height) {
		results = append(results, fmt.Sprintf("[quadC] [%d] [%d]", width, height))
	}
	if input == QuadD(width, height) {
		results = append(results, fmt.Sprintf("[quadD] [%d] [%d]", width, height))
	}
	if input == QuadE(width, height) {
		results = append(results, fmt.Sprintf("[quadE] [%d] [%d]", width, height))
	}

	if len(results) == 0 {
		fmt.Println("Not a quad function")
	} else {
		fmt.Println(strings.Join(results, " || "))
	}
}

func readInput() string {
	scanner := bufio.NewScanner(os.Stdin)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return strings.Join(lines, "\n") + "\n"
}

func getDimensions(s string) (int, int) {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	height := len(lines)
	width := 0
	if height > 0 {
		width = len(lines[0])
	}
	return width, height
}
