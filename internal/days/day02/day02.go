package day02

import (
	"bytes"
	"strconv"
	"strings"
)

type Day struct{}

const instruction = "roygbv"

func splitInput(input string) []string {
	splitInput := strings.Split(input, "")
	return splitInput
}

func instructionBuilder(instruction, input string) []string {
	var buffer bytes.Buffer
	for i := 0; i < len(splitInput(input)); i++ {
		buffer.WriteString(instruction)
	}
	return strings.Split(buffer.String(), "")
}

func (d Day) Part1(input string) (string, error) {
	startPos := 0
	distanceTravelled := 0
	splitInput := splitInput(input)
	fullInstruction := instructionBuilder(instruction, input)

	for _, char := range splitInput {
		for i := startPos; i < len(fullInstruction); i++ {
			if char == fullInstruction[i] && i != startPos {
				startPos = i
				distanceTravelled = i
				break
			}
		}
	}
	return strconv.Itoa(distanceTravelled), nil
}

func (d Day) Part2(input string) (string, error) {
	return "todo", nil
}
