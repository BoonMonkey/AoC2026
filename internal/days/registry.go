package days

import (
	"github.com/BoonMonkey/AoC2026/internal/days/day01"
	"github.com/BoonMonkey/AoC2026/internal/days/day02"
	"github.com/BoonMonkey/AoC2026/internal/days/day03"
	"github.com/BoonMonkey/AoC2026/internal/days/day04"
	"github.com/BoonMonkey/AoC2026/internal/days/day05"
	"github.com/BoonMonkey/AoC2026/internal/days/day06"
	"github.com/BoonMonkey/AoC2026/internal/solver"
)

var All = map[int]solver.Solver{
	1: day01.Day{},
	2: day02.Day{},
	3: day03.Day{},
	4: day04.Day{},
	5: day05.Day{},
	6: day06.Day{},
}
