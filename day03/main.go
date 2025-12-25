package main

import (
	"fmt"
	"os"
	"strings"
)

func getMaxJoltage(bank string) int {
	bankLength := len(bank)
	i := 0
	j := 1
	maxI := bank[i]
	maxJ := bank[j]
	for i < bankLength-1 && j < bankLength && i < j {
		if bank[i] < bank[j] {
			i = j
			j = i + 1
			maxI = max(bank[i], maxI)
			maxJ = max(bank[j], maxJ)
		}
		else {
		
		}
	}
	return int(maxI) + int(maxJ)
}

func getBanks(input string) []string {
	return strings.Split(input, "\n")
}

func solve(input string) int {
	banks := getBanks(input)
	for _, bank := range banks {
		maxJoltage := getMaxJoltage(bank)
		fmt.Printf("bank: %s maxJoltage: %d \n", bank, maxJoltage)
	}
	return 0
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	result := solve(strings.TrimSpace(string(input)))
	fmt.Println("Part 1:", result)
}
