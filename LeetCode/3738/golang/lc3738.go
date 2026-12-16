package lc3738

import "slices"

// Runtime complexity: O(n)
// Auxiliary space: O(n)
// Subjective level: medium+
// Solved on: 2026-12-16
func longestSubarray(nums []int) int {
	L := len(nums)
	before := make([]int, L) // before[i] holds the length of a nondecreasing subarray that ends at i-1
	after := make([]int, L)  // after[i] holds the length of a nondecreasing subarray starting at i+1

	before[0] = 1
	for i := 1; i < L; i++ {
		if nums[i-1] <= nums[i] {
			before[i] = before[i-1] + 1
		} else {
			before[i] = 1
		}
	}

	after[L-1] = 1
	for i := L - 2; i >= 0; i-- {
		if nums[i] <= nums[i+1] {
			after[i] = after[i+1] + 1
		} else {
			after[i] = 1
		}
	}

	// initialize the answer to the length of a longest non-decreasing subarray
	// (without replacing any number)
	ans := slices.Max(before)

	// Try every position as a replacement. It can either be possible to:
	// a) join the two ranges from (before) and (after), or
	// b) it's not possible to join the two; when nums[i-1] > nums[i+1].
	//    then use either (before+1) or (after+1), whichever is greater (longer).
	for i := range L {
		lhs, rhs := 0, 0 // instead of using guards to check for numbers without neighbors, just hardcode it.
		if i > 0 {
			lhs = before[i-1]
		}
		if i < L-1 {
			rhs = after[i+1]
		}

		if (i > 0) && (i < L-1) && (nums[i-1] > nums[i+1]) {
			// handles the case when both neighbors exist but ranges can't be merged.
			ans = max(ans, lhs+1, rhs+1)
		} else {
			// ranges can be merged, so merge them.
			ans = max(ans, lhs+1+rhs)
		}
	}
	return ans
}
