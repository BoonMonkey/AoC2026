package cli

import (
	"flag"
	"os"
)

type Config struct {
	Day   int
	Part  int
	Input string
}

func ParseFlags() Config {
	cfg := Config{}

	flagSet := flag.NewFlagSet("aoc", flag.ExitOnError)

	flagSet.IntVar(&cfg.Day, "day", 0, "Advent of Code day to run")
	flagSet.IntVar(&cfg.Part, "part", 0, "Advent of Code part to run")
	flagSet.StringVar(&cfg.Input, "input", "inputs", "Directory containing puzzle inputs")

	flagSet.Parse(os.Args[1:])

	return cfg
}
