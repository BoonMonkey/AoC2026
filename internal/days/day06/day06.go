package day06

import (
	"strings"
)

type Day struct{}

type Point struct {
	Row int
	Col int
}

func (d Day) Part1(input string) (string, error) {
	inputLines := strings.Fields(input)
	adjacent := parseGrid(inputLines)

	queue := []string{}
	seen := map[string]bool{}

	for i, id := range adjacent {
		if len(id) < 4 {
			queue = append(queue, i)
			seen[i] = true
		}
	}

	lastId := ""
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		lastId = current

		for i := range adjacent[current] {
			if !seen[i] {
				seen[i] = true
				queue = append(queue, i)
			}
		}
	}

	return lastId, nil
}

func (d Day) Part2(input string) (string, error) {
	inputLines := strings.Fields(input)
	adjacent := parseGrid(inputLines)
	grid := map[Point]string{}
	placed := map[string]bool{}
	current := ""

	for i, adj := range adjacent {
		if len(adj) == 2 {
			corner := Point{
				Row: 0,
				Col: 0,
			}
			grid[corner] = i
			placed[i] = true
			current = i
			break
		}
	}

	for col := 1; ; col++ {
		for id := range adjacent[current] {
			if !placed[id] && len(adjacent[id]) <= 3 {
				pos := Point{
					Row: 0,
					Col: col,
				}
				grid[pos] = id
				placed[id] = true
				current = id
				break
			}
		}

		if len(adjacent[current]) == 2 {
			break
		}
	}

	gridSize := len(grid)
	for row := 1; row < gridSize; row++ {
		for col := 0; col < gridSize; col++ {
			above := grid[Point{
				Row: row - 1,
				Col: col,
			}]

			for id := range adjacent[above] {
				if !placed[id] {
					pos := Point{
						Row: row,
						Col: col,
					}
					grid[pos] = id
					placed[id] = true
					break
				}
			}
		}
	}

	return current, nil
}

func parseGrid(inputLines []string) map[string]map[string]bool {
	adjacent := map[string]map[string]bool{}

	for _, line := range inputLines {
		id, adj, _ := strings.Cut(line, "-")
		lights := strings.Split(adj, ",")

		if adjacent[id] == nil {
			adjacent[id] = map[string]bool{}
		}

		for _, light := range lights {
			if adjacent[light] == nil {
				adjacent[light] = map[string]bool{}
			}
			adjacent[light][id] = true
			adjacent[id][light] = true
		}
	}

	return adjacent
}
