package lc1961

// Runtime complexity: O(n)
// Auxiliary space: O(1)
// Subjective level: easy
// Solved on: 2026-12-19
func isPrefixString(s string, words []string) bool {
	lenS := len(s)
	idxS := 0
	for _, word := range words {
		for idxW := range word {
			if word[idxW] != s[idxS] {
				return false
			}
			idxS += 1
			// when string s is completed, it's a prefix only if it happens at the words' boundary
			// (so the letter just used was the last one in the currently utilized `word`):
			if idxS == lenS {
				return idxW == len(word)-1
			}
		}
	}
	// all the words were used, but string s is still not completed.
	return false
}
