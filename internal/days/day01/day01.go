package day01

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Day struct{}

func (d Day) Part1(input string) (string, error) {
	lines := strings.Split(input, "\r\n")
	ids := map[string]int{}
	commonIds := make([]string, 0, 3)

	for _, v := range lines {
		if ids[v] <= 0 {
			ids[v] = 1
		} else {
			ids[v] += 1
		}
	}

	for range 3 {
		bestKey := ""
		bestCount := 0

		for k, v := range ids {
			if v > bestCount {
				bestKey = k
				bestCount = v
			}
		}
		commonIds = append(commonIds, bestKey)
		delete(ids, bestKey)
	}

	total := 1
	for _, id := range commonIds {
		num, err := strconv.Atoi(id)
		if err != nil {
			return "", fmt.Errorf("invalid value: %v", err)
		}
		total *= num
	}

	solution := strconv.Itoa(total)
	return solution, nil
}

func (d Day) Part2(input string) (string, error) {
	lines := strings.Split(input, "\r\n")
	ids := map[string]int{}
	commonIds := make([]string, 0, 3)

	for _, v := range lines {
		if ids[v] <= 0 {
			ids[v] = 1
		} else {
			ids[v] += 1
		}
	}

	for range 3 {
		worstKey := ""
		worstCount := math.MaxInt

		for k, v := range ids {
			if v < worstCount {
				worstKey = k
				worstCount = v
			}
		}
		commonIds = append(commonIds, worstKey)
		delete(ids, worstKey)
	}

	total := 1
	for _, id := range commonIds {
		num, err := strconv.Atoi(id)
		if err != nil {
			return "", fmt.Errorf("invalid value: %v", err)
		}
		total *= num
	}

	solution := strconv.Itoa(total)
	return solution, nil
}
