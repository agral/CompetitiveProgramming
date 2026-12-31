from typing import List


# Runtime complexity: O(1), guaranteed to stop after 2nd iteration for valid inputs.
# Auxiliary space complexity: O(1)
# Subjective level: very easy
# Solved on: 2026-12-31
class Solution:
    def findCenter(self, edges: List[List[int]]) -> int:
        # There will be one node that has >= 3 connections. It is the center of a star graph.
        # No, wait. It's even simpler. It's one center node and all the other nodes
        # are connected to it. So, just find the node that's mentioned more than once...
        seenNodes = {}
        for a, b in edges:
            if a in seenNodes:
                return a
            seenNodes[a] = True
            if b in seenNodes:
                return b
            seenNodes[b] = True
        return -42
