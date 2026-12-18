package lc3500

import "math"

// Runtime complexity: O(n^2)
// Auxiliary space: O(n)
// Subjective level: hard-
// Solved on: 2026-12-18
func minimumCost(nums []int, cost []int, k int) int64 {
	L := len(nums)
	k64 := int64(k)
	prefixSumNums64 := make([]int64, L+1)
	prefixSumCost64 := make([]int64, L+1)
	for i := range L {
		prefixSumNums64[i+1] = prefixSumNums64[i] + int64(nums[i])
		prefixSumCost64[i+1] = prefixSumCost64[i] + int64(cost[i])
	}

	// ans[i] holds the optimal cost of dividing slice nums[i:L] into subarrays.
	ans := make([]int64, L+1)
	for i := range L { // (note: from 0 to L-1)
		ans[i] = math.MaxInt64
	}
	ans[L] = 0 // a trivial corner case.

	for i := L - 1; i >= 0; i-- {
		for j := i; j < L; j++ {
			extra1 := prefixSumNums64[j+1] * (prefixSumCost64[j+1] - prefixSumCost64[i])
			extra2 := k64*(prefixSumCost64[L]-prefixSumCost64[i]) + ans[j+1]
			ans[i] = min(ans[i], extra1+extra2)
		}
	}

	return ans[0]
}
