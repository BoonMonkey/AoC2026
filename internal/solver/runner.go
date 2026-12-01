package solver

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func Run(days map[int]Solver, dayNum, part int, inputDir string) error {
	if dayNum != 0 {
		solv, ok := days[dayNum]
		if !ok {
			return fmt.Errorf("day %d is not implemented", dayNum)
		}
		return runDay(dayNum, solv, part, inputDir)
	}

	keys := make([]int, 0, len(days))
	for key := range days {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	for _, key := range keys {
		if err := runDay(key, days[key], part, inputDir); err != nil {
			return err
		}
	}
	return nil
}

func runDay(dayNum int, s Solver, part int, inputDir string) error {
	path := filepath.Join(inputDir, fmt.Sprintf("day%02d.txt", dayNum))
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading input for day %d: %w", dayNum, err)
	}

	input := strings.TrimRight(string(raw), "\r\n")

	if part == 0 || part == 1 {
		if err := runPart(dayNum, 1, input, s.Part1); err != nil {
			return err
		}
	}
	if part == 0 || part == 2 {
		if err := runPart(dayNum, 2, input, s.Part2); err != nil {
			return err
		}
	}

	return nil
}

func runPart(dayNum, partNum int, input string, fn func(string) (string, error)) error {
	start := time.Now()
	ans, err := fn(input)
	elapsed := time.Since(start)
	if err != nil {
		return fmt.Errorf("day %d part %d: %w", dayNum, partNum, err)
	}
	fmt.Printf("Day %02d Part %d: %s (%s)\n", dayNum, partNum, ans, elapsed)
	return nil
}
