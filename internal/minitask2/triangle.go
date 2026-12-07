package minitask2

import (
	"bufio"
	"fmt"
	"strconv"
)

func HandleTriangle(scanner *bufio.Scanner) {
	fmt.Print("Input triangle height (min 3): ")
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Printf("Input error: %v\n", err)
		}
		return
	}

	height, err := strconv.Atoi(scanner.Text())
	if err != nil || height < 3 {
		fmt.Println("Invalid input! Please enter a number of at least 3.")
		return
	}

	for i := height; i >= 1; i-- {
		for space := 0; space < height-i; space++ {
			fmt.Print(" ")
		}
		for j := 1; j <= i; j++ {
			fmt.Print("* ")
		}
		fmt.Println()
	}
}
