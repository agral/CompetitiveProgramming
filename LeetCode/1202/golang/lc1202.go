package lc1202

import (
	"fmt"
	"slices"
)

// Runtime complexity: O(n^2) pessimistically.
// Auxiliary space: O(n)
// Subjective level: medium+ / hard-
// Solved on: 2026-12-02
func smallestStringWithSwaps(s string, pairs [][]int) string {
	// Approach: find out the groups of "connected" indices.
	// For each of these groups, sort the contained runes alphabetically.
	// Return the string after swaps in all the groups have been performed.

	L := len(s)

	// Initially each rune is in a separate, "own" group.
	idxToGroup := make([]int, L)          // to which group ith index belongs
	groupToIndices := make(map[int][]int) // what indices are contained in group k
	for i := range L {
		idxToGroup[i] = i
		groupToIndices[i] = []int{i}
	}

	for _, pair := range pairs {
		// nah, not even needed to keep it min. Just merge contents of 1 to 0
		// (so group0 is extended with contents of group1, and group1 ceases to be)
		//minGroup := min(idxToGroup[pair[0]], idxToGroup[pair[1]])
		g0, g1 := idxToGroup[pair[0]], idxToGroup[pair[1]]
		for _, changedIdx := range groupToIndices[g1] {
			idxToGroup[changedIdx] = g0
			groupToIndices[g0] = append(groupToIndices[g0], changedIdx)
		}
		groupToIndices[g1] = []int{}
		fmt.Printf("Processed pair %v.\ngroupToIndices: %v\n\n", pair, groupToIndices)
	}

	fmt.Printf("after processing, groupToIndices=%v\n", groupToIndices)

	ans := []byte(s)
	for _, indices := range groupToIndices {
		L_i := len(indices)
		if L_i > 1 {
			// Now, for each group containing more than one char,
			// make a helper slice of size L_i, put all the chars
			// from the group there, sort it, then replace
			// the original indices with consecutive chars from helper slice.
			// That way, we're getting the optimal (lex smallest) arrangement.
			// Of course, this arrangement is also achieveable with plain swaps.
			slices.Sort(indices)
			fmt.Printf("processing group: %v\n", indices)
			sorted := make([]byte, L_i)
			for li := range L_i {
				sorted[li] = s[indices[li]]
			}
			slices.Sort(sorted)

			for li := range L_i {
				ans[indices[li]] = sorted[li]
			}
		}
	}

	return string(ans)
}
