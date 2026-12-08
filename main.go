package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/aldi-ardyansah/koda-b10-go/internal/minitask1"
	"github.com/aldi-ardyansah/koda-b10-go/internal/minitask10"
	"github.com/aldi-ardyansah/koda-b10-go/internal/minitask2"
	"github.com/aldi-ardyansah/koda-b10-go/internal/minitask3"
	"github.com/aldi-ardyansah/koda-b10-go/internal/minitask4"
	"github.com/aldi-ardyansah/koda-b10-go/internal/minitask5"
	"github.com/aldi-ardyansah/koda-b10-go/internal/minitask6"
	"github.com/aldi-ardyansah/koda-b10-go/internal/minitask7"
	"github.com/aldi-ardyansah/koda-b10-go/internal/minitask8"
	"github.com/aldi-ardyansah/koda-b10-go/internal/minitask9"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("=== Choose Menu ===")
		fmt.Println("1. Calculate Circle (Area & Circumference)")
		fmt.Println("2. Draw Inverted Triangle")
		fmt.Println("3. Insert Number on Slice")
		fmt.Println("4. Struct Example")
		fmt.Println("5. Name Searching")
		fmt.Println("6. Error Handling Example")
		fmt.Println("7. Method Greet")
		fmt.Println("8. Checkout System")
		fmt.Println("9. Daily Routine")
		fmt.Println("10. Channel")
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
			minitask1.HandleCircle(scanner)
		case "2":
			minitask2.HandleTriangle(scanner)
		case "3":
			minitask3.HandleInsertNumber()
		case "4":
			minitask4.HandleStructExample()
		case "5":
			minitask5.HandleNameSearching(minitask5.User, scanner)
		case "6":
			minitask6.HandleErrorHandling()
		case "7":
			minitask7.HandleGreet()
		case "8":
			minitask8.HandleCheckout()
		case "9":
			minitask9.DailyRoutine()
		case "10":
			minitask10.Channel()
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice! Please select 1, 2, 3, 4, 5, 6, 7, 8, 9, 10 or 0.")
		}

		fmt.Println()
	}
}
