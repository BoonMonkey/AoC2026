package main

import (
	"fmt"
	"os"

	"github.com/BoonMonkey/AoC2026/internal/cli"
	"github.com/BoonMonkey/AoC2026/internal/days"
	"github.com/BoonMonkey/AoC2026/internal/solver"
)

func main() {
	cfg := cli.ParseFlags()

	if err := solver.Run(days.All, cfg.Day, cfg.Part, cfg.Input, cfg.Parallel); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
