package day05

import (
	"strconv"
	"strings"
)

type Day struct{}

type ButtonAction struct {
	Name   string
	Action func(int) int
}

func (d Day) Part1(input string) (string, error) {
	cleanInput := strings.Split(strings.TrimRight(input, "\r\n"), "\n")
	total := 0
	for _, line := range cleanInput {
		if strings.TrimSpace(line) == "" {
			continue

		}
		buttonAction := parseButtons(strings.Fields(line))
		output := pressButtons(buttonAction)
		total += output
	}

	return strconv.Itoa(total), nil
}

func (d Day) Part2(input string) (string, error) {
	cleanInput := strings.Split(strings.TrimRight(input, "\r\n"), "\n")
	sum := 0

	for _, line := range cleanInput {
		if strings.TrimSpace(line) == "" {
			continue
		}
		queue := []int{0}
		seen := map[int]bool{0: true}

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			buttonAction := parseButtons(strings.Fields(line))

			for _, button := range buttonAction {
				next := button.Action(current)
				if next > 9999 {
					continue
				}

				if !seen[next] {
					seen[next] = true
					queue = append(queue, next)
				}
			}
		}

		for num := range seen {
			sum += num
		}
	}
	return strconv.Itoa(sum), nil
}

func parseButtons(buttons []string) []ButtonAction {
	buttonActions := []ButtonAction{}

	for _, button := range buttons {
		cleanButton := strings.ReplaceAll(strings.ReplaceAll(button, "[", ""), "]", "")
		buttonAction := ButtonAction{}

		switch {
		case strings.HasPrefix(cleanButton, "*"):
			multiplier, _ := strconv.Atoi(strings.TrimPrefix(cleanButton, "*"))
			buttonAction = ButtonAction{
				Name: "multiply",
				Action: func(current int) int {
					return current * multiplier
				},
			}
		case strings.Contains(cleanButton, "oct"):
			buttonAction = ButtonAction{
				Name: "toOctal",
				Action: func(current int) int {
					oct := strconv.FormatInt(int64(current), 8)
					octInt, _ := strconv.Atoi(oct)
					return octInt
				},
			}
		case strings.HasPrefix(cleanButton, "/"):
			divider, _ := strconv.Atoi(strings.TrimPrefix(cleanButton, "/"))
			buttonAction = ButtonAction{
				Name: "divide",
				Action: func(current int) int {
					return current / divider
				},
			}
		case strings.Contains(cleanButton, "->"):
			from, to, _ := strings.Cut(cleanButton, "->")
			buttonAction = ButtonAction{
				Name: "convert",
				Action: func(current int) int {
					currentStr := strconv.Itoa(current)
					convert := strings.ReplaceAll(currentStr, from, to)
					convertInt, _ := strconv.Atoi(convert)
					return convertInt
				},
			}
		case strings.Contains(cleanButton, "bksp"):
			buttonAction = ButtonAction{
				Name: "removeLast",
				Action: func(current int) int {
					return current / 10
				},
			}
		default:
			appendInt, _ := strconv.Atoi(cleanButton)
			buttonAction = ButtonAction{
				Name: "appendRight",
				Action: func(current int) int {
					return current*10 + appendInt
				},
			}
		}
		buttonActions = append(buttonActions, buttonAction)
	}

	return buttonActions
}

func pressButtons(buttonActions []ButtonAction) int {
	seen := map[int]bool{}
	for _, b1 := range buttonActions {
		for _, b2 := range buttonActions {
			for _, b3 := range buttonActions {
				val := 0
				val = b1.Action(val)
				seen[val] = true

				val = b2.Action(val)
				seen[val] = true

				val = b3.Action(val)
				seen[val] = true
			}
		}
	}

	sum := 0
	for num := range seen {
		sum += num
	}

	return sum
}
