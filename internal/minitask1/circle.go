package minitask1

import (
	"bufio"
	"fmt"
	"strconv"
)

const pi = 3.141592653589793

func CircleArea(r uint32) float64 {
	radius := float64(r)
	return pi * radius * radius
}

func CircleCircumference(r uint32) float64 {
	return 2 * pi * float64(r)
}

func CircleAreaAndCircumference(r uint32) (area float64, circumference float64) {
	return CircleArea(r), CircleCircumference(r)
}

func HandleCircle(scanner *bufio.Scanner) {
	fmt.Print("Input circle radius: ")
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Printf("Input error: %v\n", err)
		}
		return
	}

	radius, err := strconv.ParseUint(scanner.Text(), 10, 32)
	if err != nil || radius == 0 {
		fmt.Println("Invalid input! Please enter a positive whole number.")
		return
	}

	area, circumference := CircleAreaAndCircumference(uint32(radius))
	fmt.Printf("Radius: %d, Area: %.2f, Circumference: %.2f\n", radius, area, circumference)
}
