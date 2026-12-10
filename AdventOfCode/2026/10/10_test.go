package AoC2610

import "testing"

func Test_parts(t *testing.T) {
	testcases := []struct {
		inputFile string
		expectedA int
		expectedB int
	}{
		{"AoC2610_example.txt", 48384, -1},
		{"AoC2610_input.txt", -1, -1},
	}

	for _, tc := range testcases {
		actualA := partA(tc.inputFile)
		if actualA != tc.expectedA {
			t.Errorf("Testcase partA (%s) failed: want %d, got %d",
				tc.inputFile, tc.expectedA, actualA)
		}
		actualB := partB(tc.inputFile)
		if actualB != tc.expectedB {
			t.Errorf("Testcase partB (%s) failed: want %d, got %d",
				tc.inputFile, tc.expectedB, actualB)
		}
	}
}
