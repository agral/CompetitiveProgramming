from typing import List

# this global will be overriden when testing,
# so that isBadVersion() can have exactly the signature provided.
firstBad = 1
numCalls = 0


# have to define it myself (for testing)
def isBadVersion(version: int) -> bool:
    global firstBad, numCalls
    ans = True if version >= firstBad else False
    print(
        f"isBadVersion({version}), firstBad={firstBad}, returning {ans}, total calls {numCalls}"
    )
    numCalls += 1
    return ans


def setFirstBad(fBad: int) -> None:
    global firstBad
    firstBad = fBad


# Runtime complexity: O(log2(n))
# Auxiliary space complexity: O(1)
# Subjective level: easy+
# Solved on: 2027-01-01
class Solution:
    def firstBadVersion(self, n: int) -> int:
        # the last version (n) is guaranteed to be bad.
        # check whether the middle of range is good.
        # If good, the first bad version is somewhere in the second half.
        # If bad, the first bad version is somewhere in the first half.
        # Continue until the true first bad version is determined.
        firstBadMin, firstBadMax = 1, n
        while firstBadMin < firstBadMax:
            mid = (firstBadMin + firstBadMax) // 2
            if isBadVersion(mid):
                firstBadMax = mid
            else:
                firstBadMin = mid + 1
        return firstBadMin
