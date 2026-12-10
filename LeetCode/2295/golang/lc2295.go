package lc2295

// Runtime complexity: O(len(nums) + len(operations)) == O(n)
// Auxiliary space: O(len(nums))
// Subjective level: easy+
// Solved on: 2026-12-10
func arrayChange(nums []int, operations [][]int) []int {
	L := len(nums)

	// This works because it's guaranteed that the entries in the changed array
	// remain unique the entire time. Otherwise, it would need to map value to positions
	// but the code would be pretty much the same.
	valueToPosition := make(map[int]int) // valueToPosition[k] holds the position of integer k in nums
	for i, num := range nums {
		valueToPosition[num] = i
	}

	for _, op := range operations {
		position := valueToPosition[op[0]]
		delete(valueToPosition, op[0])
		valueToPosition[op[1]] = position
	}

	ans := make([]int, L)
	for value, position := range valueToPosition {
		ans[position] = value
	}
	return ans
}
