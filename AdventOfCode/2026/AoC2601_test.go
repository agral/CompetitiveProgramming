package AoC2601

import "testing"

func Test_partA(t *testing.T) {
	testcases := []struct {
		input_file string
		expected   int
	}{
		{"AoC2601_example.txt", 186276},
		{"AoC2601_input.txt", 134626765},
	}

	for _, tc := range testcases {
		actual := partA(tc.input_file)
		if actual != tc.expected {
			t.Errorf("Testcase partA (%v) failed: want %d, got %d",
				tc.input_file, tc.expected, actual)
		}
	}
}
