package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Range struct {
	start int
	end   int
}

func isInvalidID(id int) bool {
	idLength := len(strconv.Itoa(id))
	idString := strconv.Itoa(id)
	for i := 1; i <= idLength/2; i++ {
		pattern := idString[:i]
		repeated := strings.Repeat(pattern, idLength/i)
		if repeated == idString {
			return true
		}
	}
	return false
}

func getRanges(input string) []Range {
	var output []Range
	rangeList := strings.Split(input, ",")
	for _, r := range rangeList {
		parts := strings.Split(r, "-")
		start, _ := strconv.Atoi(parts[0])
		end, _ := strconv.Atoi(parts[1])
		output = append(output, Range{start, end})
	}
	return output
}

func solve(input string) int {
	var invalidIDs []int
	rangeList := getRanges(input)
	for _, r := range rangeList {
		for id := r.start; id <= r.end; id++ {
			if isInvalidID(id) {
				invalidIDs = append(invalidIDs, id)
			}
		}
	}
	sum := 0
	for _, id := range invalidIDs {
		sum += id
	}

	fmt.Println("invalidIDs:", invalidIDs)
	return sum
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	result := solve(strings.TrimSpace(string(input)))
	fmt.Println("Part 1:", result)
}
