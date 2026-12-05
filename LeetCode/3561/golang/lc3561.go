package lc3561

import "fmt"

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

type Stack []rune

func (s *Stack) Push(val rune) {
	*s = append(*s, val)
}

func (s *Stack) Peek() (rune, error) {
	sz := len(*s)
	if sz == 0 {
		return 0, fmt.Errorf("Peek() from an empty Stack.")
	}
	return (*s)[sz-1], nil
}

func (s *Stack) Pop() (rune, error) {
	sz := len(*s)
	if sz == 0 {
		return 0, fmt.Errorf("Pop() from an empty Stack.")
	}
	val := (*s)[sz-1]
	*s = (*s)[:sz-1]
	return val, nil
}

func (s *Stack) Len() int {
	return len(*s)
}

// Runtime complexity: O(n)
// Auxiliary space: O(n) (for the stack which may grow up to the length of the input string)
// Subjective level: medium-
// Solved on: 2026-12-05
func resultingString(s string) string {
	stack := Stack{}
	for _, ch := range s {
		if stack.Len() > 0 {
			last, _ := stack.Peek()
			diff := abs(int(ch) - int(last))
			if diff == 1 || diff == 25 {
				// e.g. 'd'-'c' == 1, 'c'-'d' == -1. And 'z' and 'a' are also consecutive (|diff| == 25).
				// This works for all consecutive pairs.
				stack.Pop() // remove the last, ignore the current. So both runes are in effect removed.
			} else {
				stack.Push(ch)
			}
		} else {
			stack.Push(ch)
		}
	}
	return string(stack)
}
