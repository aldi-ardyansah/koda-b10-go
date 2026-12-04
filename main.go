package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/aldi-ardyansah/koda-b10-go/internal"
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
			internal.HandleCircle(scanner)
		case "2":
			internal.HandleTriangle(scanner)
		case "3":
			internal.HandleInsertNumber()
		case "4":
			internal.HandleStructExample()
		case "5":
			internal.HandleNameSearching(user, scanner)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice! Please select 1, 2, 3, 4, or 0.")
		}

		fmt.Println()
	}
}
