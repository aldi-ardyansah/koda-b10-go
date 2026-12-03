package main

import "fmt"

var r float32 = 7.0

const pi float32 = 3.14

func main() {
	circleArea(pi * r * r)
	circleCircumference(pi * r * 2)
}

func circleArea(area float32) {
	fmt.Println("Luas Lingkaran: ", area)
}

func circleCircumference(circumference float32) {
	fmt.Println("Keliling Lingkaran: ", circumference)
}
