import os
import tempfile
import unittest

import andkensaku_quiz as b


def csv(rows, head):
    f = tempfile.NamedTemporaryFile("w", suffix=".csv", delete=False)
    f.write(f"Category: All categories\n\n{head},x: (United States)\n" + "".join(f"{k},{v}\n" for k, v in rows))
    f.close()
    return f.name


class TestTrends(unittest.TestCase):
    def hits(self, q, rows, head):
        path = csv(rows, head)
        try:
            return b.hits_from_trends(q, b.read_trends(path))
        finally:
            os.unlink(path)

    def test_year_month_season(self):
        weekly = [(f"2023-{m:02d}-0{d}", m * d) for m in range(1, 13) for d in (1, 8)] + [("2024-01-01", "<1")]
        self.assertEqual(self.hits({"kind": "MONTH", "year": 2023}, weekly, "Week"), [m * 4.5 for m in range(1, 13)])
        self.assertEqual(self.hits({"kind": "YEAR", "years": [2023, 2024]}, weekly, "Week"), [29.25, 0.5])

    def test_week(self):
        daily = [(f"2023-07-{d:02d}", d) for d in range(1, 32)]
        self.assertEqual(self.hits({"kind": "WEEK", "month": "2023-07"}, daily, "Day"), [4.5, 12.5, 20.5, 28])

    def test_local(self):
        geo = [("Maine", 100), ("Ohio", 25), ("Utah", 50), ("Iowa", 10)]
        self.assertEqual(self.hits({"kind": "LOCAL", "select": ["Ohio", "Utah"]}, geo, "Region"), [0.5, 1.0])


class TestHitCounts(unittest.TestCase):
    def test_g16(self):
        from andkensaku_hits import g16, from_g16

        for count, value in ((140000, 6284), (917, 3989), (5, 3077), (123456789, 9339)):
            self.assertEqual(g16(count), value)
        self.assertEqual(from_g16(9339), 123000000)


if __name__ == "__main__":
    unittest.main()
