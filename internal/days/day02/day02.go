package day02

import (
	"strconv"
	"strings"
)

type Day struct{}

func (d Day) Part1(input string) (string, error) {
	instruction := "roygbv"
	pos := 0

	for _, char := range input {
		for i := pos + 1; ; i++ {
			if byte(char) == instruction[i%len(instruction)] {
				pos = i
				break
			}
		}
	}
	return strconv.Itoa(pos), nil
}

func (d Day) Part2(input string) (string, error) {
	return d.Part1(reorderInput(input))
}

func reorderInput(input string) string {
	reverseInstruction := "rvbgyo"
	var newInput strings.Builder

	for _, char := range reverseInstruction {
		counter := strings.Count(input, string(char))
		newInput.WriteString(strings.Repeat(string(char), counter))
	}

	return newInput.String()
}
