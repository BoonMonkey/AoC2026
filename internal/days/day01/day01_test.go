package day01

import (
	"testing"

	"github.com/BoonMonkey/AoC2026/internal/testutil"
)

func TestDay01(t *testing.T) {
	input := testutil.ReadExample(t, "day01.txt")
	day := Day{}

	tests := []struct {
		name string
		fn   func(string) (string, error)
		want string
	}{
		{
			name: "Part 1",
			fn:   day.Part1,
			want: "186276",
		},
		{
			name: "Part 2",
			fn:   day.Part2,
			want: "193050",
		},
	}

	for _, testcase := range tests {
		t.Run(testcase.name, func(t *testing.T) {
			got, err := testcase.fn(input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != testcase.want {
				t.Errorf("got %q, want %q", got, testcase.want)
			}
		})
	}
}
