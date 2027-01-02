from typing import List


# Runtime complexity: O(n)
# Auxiliary space complexity: O(1)
# Subjective level: easy-
# Solved on: 2027-01-02
class Solution:
    def secondHighest(self, s: str) -> int:
        highest = -1
        secondHighest = -1
        for ch in s:
            if ch >= "0" and ch <= "9":
                digit = ord(ch) - ord("0")
                if digit > highest:
                    secondHighest = highest
                    highest = digit
                elif digit < highest and digit > secondHighest:
                    secondHighest = digit
        return secondHighest
