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

func handleInsertNumber() {
	scores := []int{50, 75, 66, 20, 32, 90}
	target := 66
	newValue := 88

	for i, v := range scores {
		if v == target {

			left := scores[:i+1]
			right := scores[i+1:]

			scores = append(left, append([]int{newValue}, right...)...)
			break
		}
	}

	for i, score := range scores {
		fmt.Printf("Index %d: %d\n", i, score)
	}
}

func handleStructExample() {
	type EducationDetail struct {
		Name   string
		Degree string
	}

	type Education struct {
		ElementarySchool EducationDetail
		MiddleSchool     EducationDetail
		HighSchool       EducationDetail
		University       EducationDetail
	}

	type Identity struct {
		Name      string
		Photo     string
		Email     string
		Age       int
		Phone     string
		Marriage  bool
		Education Education
	}

	identity := Identity{
		Name:     "Aldi Dwi Ardyansah",
		Photo:    "aldi.jpg",
		Email:    "aldi@mail.com",
		Age:      28,
		Phone:    "123-456-7890",
		Marriage: true,
		Education: Education{
			ElementarySchool: EducationDetail{
				Name:   "SD Negeri Bantar Gebang II",
				Degree: "Elementary School Certificate",
			},
			MiddleSchool: EducationDetail{
				Name:   "SMP Negeri 10 Kota Bekasi",
				Degree: "Junior High School Certificate",
			},
			HighSchool: EducationDetail{
				Name:   "SMK Negeri 2 Kota Bekasi",
				Degree: "Software Engineering",
			},
			University: EducationDetail{
				Name:   "Universitas Gadjah Mada",
				Degree: "Bachelor of Philosophy",
			},
		},
	}

	fmt.Printf(
		"Name: %s\nPhoto: %s\nEmail: %s\nAge: %d\nPhone: %s\nMarriage: %t\nEducation:\n  Elementary School: %s (%s)\n  Middle School: %s (%s)\n  High School: %s (%s)\n  University: %s (%s)\n\n",
		identity.Name,
		identity.Photo,
		identity.Email,
		identity.Age,
		identity.Phone,
		identity.Marriage,
		identity.Education.ElementarySchool.Name, identity.Education.ElementarySchool.Degree,
		identity.Education.MiddleSchool.Name, identity.Education.MiddleSchool.Degree,
		identity.Education.HighSchool.Name, identity.Education.HighSchool.Degree,
		identity.Education.University.Name, identity.Education.University.Degree,
	)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("=== Choose Menu ===")
		fmt.Println("1. Calculate Circle (Area & Circumference)")
		fmt.Println("2. Draw Inverted Triangle")
		fmt.Println("3. Insert Number on Slice")
		fmt.Println("4. Struct Example")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")
		scanner.Scan()
		choice := scanner.Text()
		fmt.Print("\n")

		switch choice {
		case "1":
			handleCircle(scanner)
		case "2":
			handleTriangle(scanner)
		case "3":
			handleInsertNumber()
		case "4":
			handleStructExample()
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice! Please select 1, 2, or 0.")
		}
	}
}
