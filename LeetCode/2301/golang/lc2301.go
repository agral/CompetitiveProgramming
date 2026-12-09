package lc2301

// Runtime complexity: O( len(s) * len(sub) ) ~= O(n^2)
// Auxiliary space: O(128*128)
// Subjective level: hard- / hard. There are harder hards... but this one is quite hard, too.
// Solved on: 2026-12-09
func matchReplacement(s string, sub string, mappings [][]byte) bool {
	lenS := len(s) // these names `s` and `sub` are official. Won't change them.
	lenSub := len(sub)

	// isMapped[src][dst] == true iff src char is allowed to be replaced with dst char.
	isMapped := make([][]bool, 128) // 128x128: there are lowercase, uppercase latin letters and digits
	for i := range 128 {            // allowed in the input (s & sub). Lower half of ASCII covers it.
		isMapped[i] = make([]bool, 128)
	}

	for _, mapping := range mappings {
		isMapped[mapping[0]][mapping[1]] = true
	}

	canReplace := func(startIdx int) bool {
		if lenSub+startIdx > lenS {
			return false // naturally can't replace when out of strings' bounds.
		}
		for i := range lenSub {
			src, dst := sub[i], s[i+startIdx]
			if (src != dst) && !isMapped[src][dst] { // if src == dst, just continue with the next iteration.
				return false // just one mismatched character is enough to reject the entire replacement.
			}
		}
		return true // found a sub that matches entirely from startIdx.
	}

	for i := range lenS {
		if canReplace(i) {
			return true // found a valid replacement!
		}
	}
	return false
}
