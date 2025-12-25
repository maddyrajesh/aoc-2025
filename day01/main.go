package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const initialValue = 50

func getMovesList(moves string) []string {
	return strings.Split(moves, "\n")
}

func getRotationCount(source int, direction string, value int) int {
	count := value / 100
	remainder := value % 100

	if direction == "L" {
		if source != 0 && remainder >= source {
			count++
		}
	} else {
		distToZero := 100 - source
		if remainder >= distToZero {
			count++
		}
	}
	return count
}

func makeRotation(source int, action string) (int, int) {
	direction := action[:1]
	value, _ := strconv.Atoi(action[1:])
	var target int

	if direction == "L" {
		target = (((source - value) % 100) + 100) % 100
	} else {
		target = (((source + value) % 100) + 100) % 100
	}

	rotationCount := getRotationCount(source, direction, value)
	return target, rotationCount
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	result := solve(strings.TrimSpace(string(input)))
	fmt.Println("Part 2:", result)
}

func solve(input string) int {
	count := 0
	source := initialValue
	moves := getMovesList(input)
	var rotationCount int

	for _, move := range moves {
		if move == "" {
			continue
		}
		source, rotationCount = makeRotation(source, move)
		count += rotationCount
	}

	return count
}
