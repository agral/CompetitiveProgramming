from typing import List


# Runtime complexity: O(n)
# Auxiliary space complexity: O(n)
# Subjective level: easy
# Solved on: 2026-12-30
class Solution:
    def kthDistinct(self, arr: List[str], k: int) -> str:
        # 1. Prepare a map of string to its count in arr, to know which one is unique:
        strToCount = {}
        for s in arr:
            if s in strToCount:
                strToCount[s] += 1
            else:
                strToCount[s] = 1

        # 2. Iterate over the array again, counting the kth unique string:
        cnt = 0
        for s in arr:
            if strToCount[s] == 1:
                cnt += 1
                if cnt == k:
                    return s

        # 3. Handle the case of k being higher than the actual count of uniques:
        return ""
