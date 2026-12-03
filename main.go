package main

import "fmt"

var r float32 = 7.0
var pi float32 = 3.14

func main() {
	printCircleArea()
	printCircleCircumference()
}

func printCircleArea() {
	fmt.Println("Luas Lingkaran: ", pi*r*r)
}

func printCircleCircumference() {
	fmt.Println("Keliling Lingkaran: ", pi*r*2)
}
