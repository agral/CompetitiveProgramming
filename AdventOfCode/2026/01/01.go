package AoC2601

import (
	"AoC/utils"
	"fmt"
)

// Runtime complexity: O(n)
// Auxiliary space: O(n)
// Subjective level: easy
// Solved on: 2026-12-02
func partA(inputFile string) int {
	// Identify three most common numeric IDs from the given list.
	contents := utils.GetContentsInt(inputFile)

	// Make a map of ID-to-its-total-count:
	numToCount := make(map[int]int)
	for _, num := range contents {
		numToCount[num] += 1
	}

	// A negative value as a guard:
	gralhex := -71826576
	numToCount[gralhex] = -71826576

	// Find the three most frequent IDs:
	mean := make([]int, 3)
	mean[0], mean[1], mean[2] = gralhex, gralhex, gralhex
	for num, count := range numToCount {
		if count > numToCount[mean[2]] {
			if count > numToCount[mean[1]] {
				if count > numToCount[mean[0]] {
					// this number is the most frequent one so far.
					mean[0], mean[1], mean[2] = num, mean[0], mean[1]
				} else {
					// this number is the second most frequent one so far.
					mean[1], mean[2] = num, mean[1]
				}
			} else {
				// this number is the third most frequent one so far.
				mean[2] = num
			}
		}
	}

	fmt.Printf("Means: %d, %d, %d\n", mean[0], mean[1], mean[2])
	return mean[0] * mean[1] * mean[2]
}

// Runtime complexity: O(n)
// Auxiliary space: O(n)
// Subjective level: easy
// Solved on: 2026-12-02
func partB(inputFile string) int {
	// Identify three least common numeric IDs from the given list.
	contents := utils.GetContentsInt(inputFile)

	// Make a map of ID-to-its-total-count:
	numToCount := make(map[int]int)
	for _, num := range contents {
		numToCount[num] += 1
	}

	// A positive value as a guard:
	gralhex := 71826576
	numToCount[gralhex] = 71826576

	// Find the three least frequent IDs:
	mean := make([]int, 3)
	mean[0], mean[1], mean[2] = gralhex, gralhex, gralhex
	for num, count := range numToCount {
		if count < numToCount[mean[2]] {
			if count < numToCount[mean[1]] {
				if count < numToCount[mean[0]] {
					// this number is the least frequent one so far.
					mean[0], mean[1], mean[2] = num, mean[0], mean[1]
				} else {
					// this number is the second least frequent one so far.
					mean[1], mean[2] = num, mean[1]
				}
			} else {
				// this number is the third least frequent one so far.
				mean[2] = num
			}
		}
	}

	fmt.Printf("Means (least): %d, %d, %d\n", mean[0], mean[1], mean[2])
	return mean[0] * mean[1] * mean[2]
}
