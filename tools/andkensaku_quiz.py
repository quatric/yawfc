"""Put new blog quiz questions ("which period/region searched this most?") into And-Kensaku's Phrase.tr2.

python3 tools/andkensaku_blog.py <src dir with the disc's .tr2 files> <questions.json> <out dir>
python3 tools/andkensaku_dls.py <out dir>

Each question replaces an existing one of the same kind, so the game's question ids, picking weights
(SET_PRIO) and voice clips stay valid. The five kinds and what QUESTION_HIT_ARRAY holds for them:
  YEAR    4 values, one per year in "select"     SEASON  12 monthly values (the game adds up the seasons)
  MONTH   12 monthly values                       WEEK    4 values, one per part of a month
  LOCAL   4 values, one per region, max 1.0
Only relative values matter, so Google Trends interest (0-100) fits as is. A question gives either "hits"
(the values) or "trends", a Google Trends CSV export (Explore > Interest over time / by subregion > Download):
  YEAR    "trends": monthly or weekly CSV, "years": [4 years]        -> yearly means
  SEASON/MONTH "trends": monthly or weekly CSV, "year": 2023          -> that year's monthly means
  WEEK    "trends": daily CSV, "month": "2023-08"                     -> means of days 1-8, 9-16, 17-24, 25-end
  LOCAL   "trends": subregion CSV, regions taken from "select"        -> scaled to the highest of the four
Other keys (all text; arrays have 4 entries, MONTH has 12 select/lane): kind, slot (1-based question to
replace), topic, reading, caption, select, select_sub, lane, comment, comment2, robo, robo_hint, gaya, gaya_com.
"""
import csv
import datetime
import json
import os
import statistics
import sys
import unicodedata

from tr2 import Tr2

KINDS = {"YEAR": 4, "SEASON": 12, "MONTH": 12, "WEEK": 4, "LOCAL": 4}
FIELDS = {  # json key -> section field
    "topic": "QUESTION_ODAI", "reading": "QUESTION_ODAI_YOMI", "caption": "QUESTION_YEAR",
    "comment": "COMMENT", "comment2": "COMMENT2", "robo": "ROBO", "robo_hint": "ROBO_HINT",
    "select": "QUESTION_SELECT", "select_sub": "QUESTION_SELECT_SUB", "lane": "QUESTION_LANE",
    "gaya": "QUESTION_GAYA_ARRAY", "gaya_com": "QUESTION_GAYA_ARRAY_COM",
}


def read_trends(path):
    """(key, value) rows of a Google Trends CSV export; key is a date or a region name."""
    rows, started = [], False
    with open(path, newline="", encoding="utf-8-sig") as f:
        for row in csv.reader(f):
            if len(row) < 2:
                continue
            if not started:  # header lines, then "Month,<topic>: (<place>)" / "Region,<topic>: (<dates>)"
                started = row[0] in ("Month", "Week", "Day", "Time", "Region", "Country", "Subregion", "Metro")
                continue
            v = row[1].strip()
            rows.append((row[0].strip(), 0.5 if v == "<1" else float(v or 0)))
    assert rows, f"{path}: no data rows"
    return rows


def by_month(rows):
    """Mean interest per "YYYY-MM" from monthly, weekly or daily rows."""
    months = {}
    for key, v in rows:
        months.setdefault(key[:7], []).append(v)
    return {m: statistics.mean(vs) for m, vs in months.items()}


def hits_from_trends(q, rows):
    kind = q["kind"]
    if kind == "LOCAL":
        regions = dict(rows)
        vals = [regions[r] for r in q.get("regions", q["select"])]
        top = max(vals)
        return [v / top for v in vals]
    if kind == "WEEK":
        days = {datetime.date.fromisoformat(k[:10]): v for k, v in rows if k.startswith(q["month"])}
        parts = [(1, 8), (9, 16), (17, 24), (25, 31)]
        return [statistics.mean(v for d, v in days.items() if a <= d.day <= b) for a, b in parts]
    months = by_month(rows)
    if kind == "YEAR":
        return [statistics.mean(v for m, v in months.items() if m.startswith(str(y))) for y in q["years"]]
    return [months[f"{q['year']}-{m:02d}"] for m in range(1, 13)]


def fmt(v):
    return str(round(v, 3))


def width(s):
    """Display width in half-width cells (the game's text is mostly full-width Japanese)."""
    return sum(2 if unicodedata.east_asian_width(c) in "WF" else 1 for c in s)


def widest(phrase, field):
    """Widest text the disc has in a field, over all five kinds."""
    vals = [v for k in KINDS for v in phrase[f"503_BLOG_{field}_1_2_{k}"].values.values()]
    return max(width(x) for v in vals for x in (v if isinstance(v, list) else [v]))


def apply(phrase, q, base):
    kind = q["kind"]
    assert kind in KINDS, f"unknown kind {kind}"
    sec = lambda f: phrase[f"503_BLOG_{f}_1_2_{kind}"]
    slot = q["slot"]
    assert slot in sec("QUESTION_ODAI").values, f"{kind} has no question {slot}"
    hits = q.get("hits") or hits_from_trends(q, read_trends(os.path.join(base, q["trends"])))
    assert len(hits) == KINDS[kind], f"{kind} needs {KINDS[kind]} values, got {len(hits)}"
    sec("QUESTION_HIT_ARRAY").values[slot] = ([fmt(v) for v in hits] + [""] * 12)[:12]
    for key, field in FIELDS.items():
        old = sec(field).values[slot]
        if key not in q:
            assert key in ("select_sub",), f"{kind} {slot}: missing {key}"
            new = [""] * len(old)
        elif isinstance(old, list):
            assert len(q[key]) <= len(old), f"{kind} {slot}: {key} has more than {len(old)} entries"
            new = list(q[key]) + [""] * (len(old) - len(q[key]))
        else:
            new = q[key]
        # shortcut: the real limits are the game's text boxes; the disc's widest text is a safe stand-in until tested
        for s in new if isinstance(new, list) else [new]:
            if width(s) > widest(phrase, field):
                print(f"  warning: {kind} {slot} {key} wider than anything on the disc: {s!r}")
        sec(field).values[slot] = new
    return hits


def main():
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    src, qfile, out = sys.argv[1:]
    phrase = Tr2(open(os.path.join(src, "Phrase.tr2"), "rb").read())
    for q in json.load(open(qfile, encoding="utf-8")):
        hits = apply(phrase, q, os.path.dirname(qfile))
        print(q["kind"], q["slot"], q["topic"], [fmt(v) for v in hits])
    os.makedirs(out, exist_ok=True)
    with open(os.path.join(out, "Phrase.tr2"), "wb") as f:
        f.write(phrase.build(0x1A0000))
    for name in ("Double00.tr2", "Double01.tr2", "Double02.tr2", "Misc.tr2", "Puzzle.tr2"):
        dst = os.path.join(out, name)
        if not os.path.exists(dst):
            os.link(os.path.join(src, name), dst)


if __name__ == "__main__":
    main()
