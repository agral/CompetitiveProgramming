import unittest

from lc1791 import Solution


class Test_findCenter(unittest.TestCase):
    def test(self):
        s = Solution()
        self.assertEqual(s.findCenter([[1, 2], [2, 3], [4, 2]]), 2)
        self.assertEqual(s.findCenter([[1, 2], [5, 1], [1, 3], [1, 4]]), 1)


if __name__ == "__main__":
    unittest.main()
