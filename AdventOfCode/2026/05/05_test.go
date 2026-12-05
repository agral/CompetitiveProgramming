package AoC2605

import "testing"

func Test_partA(t *testing.T) {
	testcases := []struct {
		input_file string
		expectedA  int
		expectedB  int
	}{
		{"AoC2605_example.txt", 4268, 35332647},
		{"AoC2605_input.txt", -1, -1},
	}

	for _, tc := range testcases {
		actualA := partA(tc.input_file)
		if actualA != tc.expectedA {
			t.Errorf("Testcase partA (%v) failed: want %d, got %d",
				tc.input_file, tc.expectedA, actualA)
		}

		actualB := partB(tc.input_file)
		if actualB != tc.expectedB {
			t.Errorf("Testcase partB (%v) failed: want %d, got %d",
				tc.input_file, tc.expectedB, actualB)
		}
	}
}
