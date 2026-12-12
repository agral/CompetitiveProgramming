package lc3732

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Runtime complexity: O(n)
// Auxiliary space: O(1)
// Subjective level: easy
// Solved on: 2026-12-12
func maxProduct(nums []int) int64 {
	// every entry in the `nums` array is between <-10e5, +10e5>.
	// So, given that any entry can be changed to either -10e5 or 10e5,
	// just find the two values with maximum absolute value.
	// The answer then is their product, times either -10e5 or 10e5,
	// whatever makes the net result positive. Don't even track the signs,
	// just store the absolute (positive) value.
	best := abs(nums[0])
	secondBest := abs(nums[1])
	if secondBest > best { // switch the values if necessary, but keep best >= secondBest.
		best, secondBest = secondBest, best
	}

	L := len(nums)
	for i := 2; i < L; i++ {
		val := abs(nums[i])
		if val > secondBest {
			if val > best {
				secondBest = best
				best = val
			} else {
				secondBest = val
			}
		}
	}

	return int64(best) * int64(secondBest) * int64(100_000)
}
