package AoC2601

import "testing"

func Test_parts(t *testing.T) {
	testcases := []struct {
		input_file string
		expectedA  int
		expectedB  int
	}{
		{"AoC2601_example.txt", 186276, 193050},
		{"AoC2601_input.txt", 134626765, 220355787},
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
