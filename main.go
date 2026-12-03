package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func circleArea(r uint32) float32 {
	return 3.14 * float32(r*r)
}

func circleCircumference(r uint32) float32 {
	return 2 * 3.14 * float32(r)
}

func circleAreaAndCircumference(r uint32) (area float32, circumference float32) {
	area = circleArea(r)
	circumference = circleCircumference(r)
	return
}

func handleCircle(scanner *bufio.Scanner) {
	fmt.Print("Input circle radius: ")
	scanner.Scan()

	radius, err := strconv.ParseUint(scanner.Text(), 10, 32)
	if err != nil {
		fmt.Println("Invalid input! Please enter a positive whole number.")
		return
	}

	area, circumference := circleAreaAndCircumference(uint32(radius))
	fmt.Printf("Radius: %d, Area: %.2f, Circumference: %.2f\n", radius, area, circumference)
}

func handleTriangle(scanner *bufio.Scanner) {
	fmt.Print("Input triangle height (min 3): ")
	scanner.Scan()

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
			fmt.Print("*")
		}
		fmt.Println()
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("=== Choose Menu ===")
		fmt.Println("1. Calculate Circle (Area & Circumference)")
		fmt.Println("2. Draw Inverted Triangle")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			handleCircle(scanner)
		case "2":
			handleTriangle(scanner)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice! Please select 1, 2, or 0.")
		}
	}
}
