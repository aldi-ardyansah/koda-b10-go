package internal

import "fmt"

func HandleInsertNumber() {
	scores := []int{50, 75, 66, 20, 32, 90}
	target := 66
	newValue := 88

	for i, value := range scores {
		if value == target {
			scores = append(scores, 0)
			copy(scores[i+2:], scores[i+1:])
			scores[i+1] = newValue
			break
		}
	}

	for i, score := range scores {
		fmt.Printf("Index %d: %d\n", i, score)
	}
}
