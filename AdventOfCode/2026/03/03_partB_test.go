package AoC2603

import (
	"AoC/utils"
	"testing"
)

func Test_partB(t *testing.T) {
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
			".#...",
			"....#",
			".....",
			"#....",
			"...#.",
		}, 1},
		{[]string{
			"..#..",
			".....",
			"#...#",
			".....",
			"..#..",
		}, 1},
		{[]string{
			"....#..",
			".......",
			"#......",
			".......",
			"......#",
			".......",
			"..#....",
		}, 1},
		{[]string{
			"#..#..#",
			".......",
			".......",
			"#..#..#",
			".......",
			".......",
			"#..#..#",
		}, 6}, // yes, six. Remember to count the "medium" one, rotated 45 degrees from origin.
		{[]string{
			"..#....",
			"....#..",
			".#....#",
			"...#...",
			"#....#.",
			"..#....",
			"....#..",
		}, 6}, // similar case, six as above, just tilted.
		{[]string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, 5}, // I can see three of these at the time of writing the testcases.
		{[]string{
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
		}, 196},
	}
	for i, tc := range testcases {
		actual := partB(tc.input)
		if actual != tc.expected {
			t.Errorf("Testcase partB#%02d (%v) failed: want %d, got %d",
				i+1, tc.input, tc.expected, actual)
		}
	}
}

func Test_solve_partB(t *testing.T) {
	input := utils.GetContents("AoC2603_input.txt")
	actual := partB(input)
	if actual != -1 {
		t.Errorf("test_solve_partB solution: %d\n", actual)
	}
}
