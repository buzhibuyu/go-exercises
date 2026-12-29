package main

import "fmt"

func addScore(scores []int, score int) []int {
	scores = append(scores, score)
	return scores
}

func deleteScore(scores []int, index int) ([]int, error) {
if index < 0 || index >= len(scores) {
		return scores, fmt.Errorf("invalid index: %d", index)
	}
	scores = append(scores[:index], scores[index+1:]...)
	
	return scores, nil
}

func updateScore(scores []int, index int, score int) error {
	if index < 0 || index >= len(scores) {
		return fmt.Errorf("invalid index: %d", index)
	}
	scores[index] = score
	return nil
}

func printScores(scores []int) {
	for _, score := range scores {
		fmt.Println(score)
	}
}

func main() {
	scores := []int{80, 90, 75}

	scores = addScore(scores, 100)
	fmt.Println(scores)

	scores, err := deleteScore(scores, 1)
	fmt.Println(err, scores)

	err = updateScore(scores, 0, 95)
	fmt.Println(err, scores)

	printScores(scores)
}
