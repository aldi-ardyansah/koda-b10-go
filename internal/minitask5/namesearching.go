package minitask5

import (
	"bufio"
	"fmt"
	"strings"
)

var User = []string{
	"Aldi Dwi Ardyansah",
	"Rani Rahma",
	"Rima Aviyani",
	"Erin Karlina",
	"Karmawan",
	"Yulih",
	"Wati Nurwati",
	"Tatang",
}

func SearchPerson(users []string, keyword string) []string {
	results := make([]string, 0)

	keyword = strings.TrimSpace(strings.ToLower(keyword))
	if keyword == "" {
		return results
	}

	for _, user := range users {
		if strings.Contains(strings.ToLower(user), keyword) {
			results = append(results, user)
		}
	}

	return results
}

func HandleNameSearching(users []string, scanner *bufio.Scanner) {
	fmt.Print("Input name to search: ")

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Printf("Input error: %v\n", err)
		}
		return
	}

	keyword := scanner.Text()
	results := SearchPerson(users, keyword)

	if len(results) == 0 {
		fmt.Println("No matching names found.")
		return
	}

	fmt.Println("Search results:")
	for i, name := range results {
		fmt.Printf("%d. %s\n", i+1, name)
	}
}
