package lc3983

// Runtime complexity: O(LS+LT), or maybe O(max(LS, LT))...?
// Auxiliary space: O(1)
// Subjective level: hard
// Solved on: 2026-12-11
func canMakeSubsequence(s string, t string) bool {
	LS := len(s)
	LT := len(t)
	if LS > LT { // a micro-optimization; don't analyze subsequences longer than target.
		return false
	}

	// Substrings: s[0:ps], s[0:psr]; t[0:pt] are such that a subsequence can be made.
	// Note: Got the hint about using ps/psr pair from the internet.

	ps := 0  // currently analyzed position in s (subsequence); replacing NOT used
	psr := 0 // currently analyzed position in s; with replacing already used up.
	pt := 0  // current position in the target string t.

	// Extend the three "pointers" until the end of both strings is reached.
	// (both ends, of s and of t, will be reached in the same step).
	for psr < LS && pt < LT {
		// if characters at psr and pt match, move psr forward.
		// pt will be moved forward at the end of this cycle.
		if s[psr] == t[pt] {
			psr += 1
		}

		// The invariant is: replacement position can never occur before ps, plus
		// one character (that is being replaced).
		if ps+1 > psr {
			psr = ps + 1
		}

		// Then if also it's possible to move forward without using up the replacement, do so:
		if s[ps] == t[pt] {
			ps += 1
		}

		pt += 1
	}
	return psr == LS
}
