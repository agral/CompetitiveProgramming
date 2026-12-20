package lc2104

type Stack []int

func (s *Stack) Push(val int) {
	*s = append(*s, val)
}

func (s *Stack) Pop() int {
	sz := len(*s)
	if sz == 0 {
		panic("Pop() from an empty Stack")
	}
	val := (*s)[sz-1]
	*s = (*s)[:sz-1]
	return val
}

// Same as Pop(), but does not remove the accessed element from the stack.
func (s *Stack) Top() int {
	sz := len(*s)
	if sz == 0 {
		panic("Top() on an empty Stack.")
	}
	val := (*s)[sz-1]
	return val
}

func (s *Stack) Empty() bool {
	return len(*s) == 0
}

// Runtime complexity: O(n)
// Auxiliary space: O(n)
// Subjective level: medium+
// Solved on: 2026-12-20
func subArrayRanges(nums []int) int64 {
	L := len(nums)
	previousLt := make([]int, L) // previousLt[i] holds the index of the last nums entry
	nextLt := make([]int, L)     // before i, that's smaller than nums[i].
	previousGt := make([]int, L) // Same logic for nextLt, prevousGt, nextGt.
	nextGt := make([]int, L)
	for i := range L {
		previousLt[i] = -1
		previousGt[i] = -1
		nextLt[i] = L
		nextGt[i] = L
	}

	stackLt := Stack{}
	for i := range L {
		for !stackLt.Empty() && nums[stackLt.Top()] < nums[i] {
			idx := stackLt.Pop()
			nextLt[idx] = i
		}
		if !stackLt.Empty() {
			previousLt[i] = stackLt.Top()
		}
		stackLt.Push(i)
	}

	stackGt := Stack{}
	for i := range L {
		for !stackGt.Empty() && nums[stackGt.Top()] > nums[i] {
			idx := stackGt.Pop()
			nextGt[idx] = i
		}
		if !stackGt.Empty() {
			previousGt[i] = stackGt.Top()
		}
		stackGt.Push(i)
	}

	ans := int64(0)
	for i := range L {
		ans -= int64(nums[i]) * int64(i-previousGt[i]) * int64(nextGt[i]-i)
		ans += int64(nums[i]) * int64(i-previousLt[i]) * int64(nextLt[i]-i)
	}

	//minPrefix := make([]int64, L) // minPrefix[i] = min(nums[0], nums[1], ..., nums[i-1])
	//maxPrefix := make([]int64, L) // maxPrefix[i] := max(nums[0, nums[1], ..., nums[i-1])
	//minSuffix := make([]int64, L) // minSuffix[i] := min(nums[i+1], nums[i+2], ..., nums[L-1])
	//maxSuffix := make([]int64, L) // maxSuffix[i] := max(nums[i+1], nums[i+2], ..., nums[L-1])
	return ans
}
