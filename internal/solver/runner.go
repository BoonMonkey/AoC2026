package solver

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

func Run(days map[int]Solver, dayNum, part int, inputDir string, parallel bool) error {
	if dayNum != 0 {
		solv, ok := days[dayNum]
		if !ok {
			return fmt.Errorf("day %d is not implemented", dayNum)
		}

		out, err := runDay(dayNum, solv, part, inputDir)
		if err != nil {
			return err
		}
		fmt.Print(out)
		return nil
	}

	keys := make([]int, 0, len(days))
	for key := range days {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	if parallel {
		type dayResult struct {
			output string
			err    error
		}

		results := make([]dayResult, len(keys))

		var waitgroup sync.WaitGroup
		for idx, key := range keys {
			waitgroup.Add(1)
			go func(i, day int) {
				defer waitgroup.Done()
				out, err := runDay(day, days[day], part, inputDir)
				results[i] = dayResult{output: out, err: err}

			}(idx, key)
		}
		waitgroup.Wait()

		for _, result := range results {
			if result.err != nil {
				return result.err
			}
			fmt.Print(result.output)
		}
	} else {
		for _, key := range keys {
			out, err := runDay(key, days[key], part, inputDir)
			if err != nil {
				return err
			}
			fmt.Print(out)
		}
	}
	return nil
}

func runDay(dayNum int, s Solver, part int, inputDir string) (string, error) {
	path := filepath.Join(inputDir, fmt.Sprintf("day%02d.txt", dayNum))
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading input for day %d: %w", dayNum, err)
	}

	input := strings.TrimRight(string(raw), "\r\n")

	var out strings.Builder

	if part == 0 || part == 1 {
		res, err := runPart(dayNum, 1, input, s.Part1)
		if err != nil {
			return "", err
		}

		out.WriteString(res)
	}
	if part == 0 || part == 2 {
		res, err := runPart(dayNum, 2, input, s.Part2)
		if err != nil {
			return "", err
		}
		out.WriteString(res)
	}

	return out.String(), nil
}

func runPart(dayNum, partNum int, input string, fn func(string) (string, error)) (string, error) {
	start := time.Now()
	ans, err := fn(input)
	elapsed := time.Since(start)
	if err != nil {
		return "", fmt.Errorf("day %d part %d: %w", dayNum, partNum, err)
	}
	return fmt.Sprintf("Day %02d Part %d: %s (%s)\n", dayNum, partNum, ans, elapsed), nil
}
