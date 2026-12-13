package AoC2603

import (
	"AoC/utils"
	"testing"
)

func Test_partA(t *testing.T) {
	testcases := []struct {
		input    []string
		expected int
	}{
		{[]string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		}, 1},
		{[]string{
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		}, 1},
		{[]string{
			".....",
			".....",
			".##..",
			".##..",
			".....",
		}, 1},
		{[]string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, 1},
		{[]string{
			"#..#",
			".##.",
			".##.",
			"#..#",
		}, 2},
		{[]string{
			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		}, 2},
		{[]string{
			"#...#..",
			".......",
			"..#...#",
			".......",
			"#...#..",
			".......",
			"..#...#",
		}, 2},
		{[]string{
			".##..",
			".##.#",
			".....",
			"#.##.",
			"..##.",
		}, 2},
		{[]string{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		}, 5},
		{[]string{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		}, 30},
	}
	for i, tc := range testcases {
		actual := partA(tc.input)
		if actual != tc.expected {
			t.Errorf("Testcase Foo#%02d (%v) failed: want %d, got %d",
				i+1, tc.input, tc.expected, actual)
		}
	}
}

func Test_solve_partA(t *testing.T) {
	input := utils.GetContents("AoC2603_input.txt")
	actual := partA(input)
	if actual != -1 {
		t.Errorf("test_solve_partA solution: %d\n", actual)
	}
}
