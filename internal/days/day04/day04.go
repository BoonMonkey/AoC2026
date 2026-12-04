package day04

import (
	"strconv"
	"strings"
)

type Day struct{}

func (d Day) Part1(input string) (string, error) {
	splitInput := strings.Fields(input)
	requiredInstruction := 0
	for _, si := range splitInput {
		for p := 1; p <= len(si); p++ {
			pattern := make([]byte, p)

			valid := true
			for i, ch := range si {
				if ch == '?' {
					continue
				}

				col := i % p
				if pattern[col] == 0 {
					pattern[col] = byte(ch)
				} else if pattern[col] != byte(ch) {
					valid = false
					break
				}
			}

			if valid == true {
				requiredInstruction += p
				break
			}
		}
	}

	return strconv.Itoa(requiredInstruction), nil
}

func (d Day) Part2(input string) (string, error) {
	jointInput := strings.Join(strings.Fields(input), "")
	out, err := d.Part1(jointInput)
	if err != nil {
		return "", err
	}
	return out, nil
}
