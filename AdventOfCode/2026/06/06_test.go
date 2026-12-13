package AoC2606

import "testing"

func Test_partA(t *testing.T) {
	testcases := []struct {
		input_file string
		expectedA  int
		expectedB  int
	}{
		{"AoC2606_example.txt", 6, -1},
		{"AoC2606_input.txt", -1, -1},
	}

	for _, tc := range testcases {
		actualA := partA(tc.input_file)
		if actualA != tc.expectedA {
			t.Errorf("Testcase partA failed: want %d, got %d",
				tc.expectedA, actualA)
		}

		/*
			actualB := partB(tc.input_file)
			if actualB != tc.expectedB {
				t.Errorf("Testcase partB failed: want %d, got %d",
					tc.expectedB, actualB)
			}
		*/
	}
}
