package main

import "fmt"

func circleArea(r uint32) float32 {
	return 3.14 * float32(r*r)
}

func circleCircumference(r uint32) float32 {
	return 2 * 3.14 * float32(r)
}

func circleAreaAndCircumference(r uint32) (float32, float32) {
	return circleArea(r), circleCircumference(r)
}

func main() {
	var radius uint32 = 5
	area, circumference := circleAreaAndCircumference(radius)
	fmt.Printf("Radius: %d, Area: %.2f, Circumference: %.2f\n", radius, area, circumference)
}
