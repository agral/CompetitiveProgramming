package lc2086

// Runtime complexity: O(n)
// Auxiliary space: O(1)
// Subjective level: easy+ / medium-
// Solved on: 2026-12-07
func minimumBuckets(hamsters string) int {
	L := len(hamsters)
	numBuckets := 0
	lastBucket := -42
	for i := range L { // invariant kept: all the hamsters before i are already fed.
		if hamsters[i] == 'H' {
			/* Can be checked for later, less checks overall that way.
			if i > 0 && hamsters[i-1] == 'H' && i+1 < L && hamsters[i+1] == 'H' {
				return -1
			}
			*/

			// don't feed the hamster if it's already being fed from the left side:
			if lastBucket != i-1 {
				// always put a bucket to the right, if possible.
				if i+1 < L && hamsters[i+1] == '.' {
					lastBucket = i + 1
					numBuckets++
				} else if i > 0 && hamsters[i-1] == '.' { // and to the left, if right not available.
					lastBucket = i - 1
					numBuckets++
				} else { // if both left and right side are not available, this hamster can't be fed.
					return -1
				}
			}
		}
	}
	return numBuckets
}
