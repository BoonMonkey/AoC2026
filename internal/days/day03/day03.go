package day03

import (
	"strconv"
	"strings"
)

type Day struct{}

type Point struct {
	Row int
	Col int
}

func (d Day) Part1(input string) (string, error) {
	return squareFind(input, false), nil
}

func (d Day) Part2(input string) (string, error) {
	return squareFind(input, true), nil
}

func toGrid(input string) map[Point]bool {
	gridPoints := map[Point]bool{}
	splitInput := strings.Fields(input)

	for r, rv := range splitInput {
		for c, cv := range rv {
			point := Point{
				Row: r,
				Col: c,
			}

			if cv == '#' {
				gridPoints[point] = true
			}
		}
	}

	return gridPoints
}

func squareFind(input string, rotation bool) string {
	grid := toGrid(input)
	count := 0

	for p1 := range grid {
		for p2 := range grid {
			if !rotation {
				if p1.Row < p2.Row && p1.Col < p2.Col && p2.Row-p1.Row == p2.Col-p1.Col {
					topRight := Point{Row: p1.Row, Col: p2.Col}
					bottomLeft := Point{Row: p2.Row, Col: p1.Col}

					if grid[topRight] && grid[bottomLeft] {
						count++
					}
				}
			} else {
				if p1 == p2 {
					continue
				}

				dr := p2.Row - p1.Row
				dc := p2.Col - p1.Col

				p3 := Point{Row: p2.Row + dc, Col: p2.Col - dr}
				p4 := Point{Row: p1.Row + dc, Col: p1.Col - dr}

				if grid[p3] && grid[p4] {
					count++
				}
			}
		}
	}

	if rotation {
		count /= 4
	}
	return strconv.Itoa(count)
}
