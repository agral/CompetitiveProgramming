package lc1844

// Runtime complexity: O(n)
// Auxiliary space: O(n) (for the construction of the string buffer.)
// Subjective level: trivially easy
// Solved on: 2026-12-13
func replaceDigits(s string) string {
	L := len(s)
	buffer := []byte(s)
	for i := 1; i < L; i += 2 {
		buffer[i] = buffer[i-1] + buffer[i] - '0'
	}
	return string(buffer)
}
