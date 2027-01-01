import unittest

from lc0278 import Solution
from lc0278 import setFirstBad


class Test_firstBadVersion(unittest.TestCase):
    def test(self):
        s = Solution()
        setFirstBad(4)
        self.assertEqual(s.firstBadVersion(5), 4)

        setFirstBad(1)
        self.assertEqual(s.firstBadVersion(1), 1)


if __name__ == "__main__":
    unittest.main()
