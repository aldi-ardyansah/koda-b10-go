package main

import (
	"bufio"
	"fmt"
	"os"

	circle "github.com/aldi-ardyansah/koda-b10-go/internal/minitask1"
	triangle "github.com/aldi-ardyansah/koda-b10-go/internal/minitask2"
	number "github.com/aldi-ardyansah/koda-b10-go/internal/minitask3"
	structexample "github.com/aldi-ardyansah/koda-b10-go/internal/minitask4"
	namesearching "github.com/aldi-ardyansah/koda-b10-go/internal/minitask5"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	user := []string{
		"Aldi Dwi Ardyansah",
		"Rani Rahma",
		"Rima Aviyani",
		"Erin Karlina",
		"Karmawan",
		"Yulih",
		"Wati Nurwati",
		"Tatang",
	}

	for {
		fmt.Println("=== Choose Menu ===")
		fmt.Println("1. Calculate Circle (Area & Circumference)")
		fmt.Println("2. Draw Inverted Triangle")
		fmt.Println("3. Insert Number on Slice")
		fmt.Println("4. Struct Example")
		fmt.Println("5. Name Searching")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintf(os.Stderr, "Input error: %v\n", err)
			}
			fmt.Println("\nGoodbye!")
			return
		}

		choice := scanner.Text()
		fmt.Println()

		switch choice {
		case "1":
			circle.HandleCircle(scanner)
		case "2":
			triangle.HandleTriangle(scanner)
		case "3":
			number.HandleInsertNumber()
		case "4":
			structexample.HandleStructExample()
		case "5":
			namesearching.HandleNameSearching(user, scanner)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice! Please select 1, 2, 3, 4, or 0.")
		}

		fmt.Println()
	}
}
