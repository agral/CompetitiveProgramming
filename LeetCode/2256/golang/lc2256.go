package lc2256

import (
	"math"
)

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// Runtime complexity: O(n)
// Auxiliary space: O(1)
// Subjective level: medium-. Bit tedious.
// Solved on: 2026-12-08
func minimumAverageDifference(nums []int) int {
	L := len(nums)
	L64 := int64(L)

	// 1. Calculate the sum of all elements of the slice, called `total`:
	total := int64(0)
	for _, num := range nums {
		total += int64(num)
	}

	// The last element's `average` can't be calculated in the loop, as it would have invoked division by zero.
	// (as it's all the contents of the array in left hand side, minus zero elements in right hand side).
	// Put its value as an initial candidate answer. It will likely be overwritten in the loop.

	// No, it has to be calculated in a loop. The order matters too.
	// What a strange idea: the average of zero elements being zero...
	ans := 0
	var minSoFar int64 = math.MaxInt64
	sumLeft := int64(0)
	sumRight := total
	for i := int64(0); i < L64-1; i++ {
		sumLeft += int64(nums[i])
		sumRight -= int64(nums[i])
		diff := abs(sumLeft/(i+1) - sumRight/(L64-1-i))
		if diff < minSoFar {
			ans = int(i)
			minSoFar = diff
			if diff == 0 { // An optimization: this is the optimal answer; won't get better.
				return int(i)
			}
		}
	}
	// Finally check, maybe the last element (all-values-to-the-left-part) is the answer:
	nanDiff := abs(total / L64) // (minus zero-divide-by-zero, but Golang won't allow this chicanery)
	if nanDiff < minSoFar {
		ans = L - 1
	}

	return ans
}
