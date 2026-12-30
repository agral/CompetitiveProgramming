import unittest

from lc2053 import Solution


class Test_kthDistinct(unittest.TestCase):
    def test(self):
        s = Solution()
        self.assertEqual(s.kthDistinct(["d", "b", "c", "b", "c", "a"], 2), "a")
        self.assertEqual(s.kthDistinct(["aaa", "aa", "a"], 1), "aaa")
        self.assertEqual(s.kthDistinct(["a", "b", "a"], 3), "")


if __name__ == "__main__":
    unittest.main()
