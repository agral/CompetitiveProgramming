package lc3884

// Runtime complexity: O(n)
// Auxiliary space: O(1)
// Subjective level: trivially easy
// Solved on: 2026-12-04
func firstMatchingIndex(s string) int {
	L := len(s)
	for i := 0; i <= L/2; i++ {
		if s[i] == s[L-1-i] {
			return i
		}
	}
	return -1
}
