import unittest

from lc1796 import Solution


class Test_secondHighest(unittest.TestCase):
    def test(self):
        s = Solution()
        self.assertEqual(s.secondHighest("dfa12321afd"), 2)
        self.assertEqual(
            s.secondHighest("abc1111"), -1
        )  # there's no second highest digit, only "1".
        self.assertEqual(s.secondHighest("abcabcabc"), -1)  # there are no digits at all
        self.assertEqual(s.secondHighest("1234"), 3)
        self.assertEqual(s.secondHighest("987654321"), 8)


if __name__ == "__main__":
    unittest.main()
