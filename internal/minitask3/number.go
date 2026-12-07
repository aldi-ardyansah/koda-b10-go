package minitask3

import "fmt"

func HandleInsertNumber() {
	scores := []int{50, 75, 66, 20, 32, 90}
	target := 66
	newValue := 88

	result := make([]int, 0, len(scores)+1)
	for i, value := range scores {
		if value == target {
			result = append(result, scores[:i+1]...)
			result = append(result, newValue)
			result = append(result, scores[i+1:]...)
			break
		}
	}

	for i, score := range result {
		fmt.Printf("Index %d: %d\n", i, score)
	}
}
