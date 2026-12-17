"""Search result counts for And-Kensaku content, and the game's 16-bit hit-count format.

python3 tools/andkensaku_hits.py <cache.json> <term> [<term> ...]   # fetch (cached) counts and print them

The game stores counts as a 10-bit mantissa m and a 4-bit exponent e, (e << 10) | m, and reads them back as
m when e <= 3, else m * 10**(e - 3) (0x8001afec; table of powers of ten at 0x8049d598).

Counts come from Google through SerpApi (search_information.total_results) when SERPAPI_KEY is set, else
from the Wikipedia search API (totalhits, no key needed). Terms with a space are searched as exact phrases,
like the game's own phrase counts. Every count is kept in the cache file, so each term is fetched only once.
"""

import json
import os
import sys
import time
import urllib.parse
import urllib.request

UA = "yawfc-andkensaku-tools/1.0 (https://github.com/quatric/yawfc)"


def g16(count):
    """Encode a count in the game's 16-bit format, 3 significant digits, the way the disc's values are."""
    count, e = max(0, int(count)), 3
    while round(count / 10 ** (e - 3)) >= 1000:
        e += 1
    assert e < 16, f"{count} is too large"
    return e << 10 | round(count / 10 ** (e - 3))


def from_g16(v):
    e, m = v >> 10 & 15, v & 0x3FF
    return m if e <= 3 else m * 10 ** (e - 3)


def _get(url, headers=()):
    req = urllib.request.Request(url, headers={"User-Agent": UA, **dict(headers)})
    for attempt in range(5):
        try:
            with urllib.request.urlopen(req, timeout=30) as r:
                return json.load(r)
        except urllib.error.HTTPError as e:
            if e.code not in (429, 500, 502, 503) or attempt == 4:
                raise
            time.sleep(5 * 2**attempt)


def _query(term):
    return f'"{term}"' if " " in term else term


def fetch_serpapi(term, key):
    q = urllib.parse.urlencode(
        {"engine": "google", "q": _query(term), "hl": "en", "gl": "us", "num": 10, "api_key": key}
    )
    return int(_get("https://serpapi.com/search.json?" + q).get("search_information", {}).get("total_results", 0))


def fetch_wikipedia(term):
    q = urllib.parse.urlencode(
        {
            "action": "query",
            "list": "search",
            "srsearch": _query(term),
            "srinfo": "totalhits",
            "srprop": "",
            "srlimit": 1,
            "format": "json",
        }
    )
    time.sleep(0.5)  # be polite: well under Wikimedia's API limits
    return int(_get("https://en.wikipedia.org/w/api.php?" + q)["query"]["searchinfo"]["totalhits"])


class Hits:
    """Cached counts: {"source": ..., "counts": {term: count}}. Switching source refetches everything."""

    def __init__(self, path):
        self.path = path
        self.key = os.environ.get("SERPAPI_KEY")
        self.source = "google-serpapi" if self.key else "wikipedia"
        data = json.load(open(path)) if os.path.exists(path) else {}
        self.counts = data.get("counts", {}) if data.get("source") == self.source else {}

    def __getitem__(self, term):
        if term not in self.counts:
            self.counts[term] = fetch_serpapi(term, self.key) if self.key else fetch_wikipedia(term)
            if len(self.counts) % 25 == 0:
                self.save()
        return self.counts[term]

    def save(self):
        with open(self.path, "w", encoding="utf-8") as f:
            json.dump(
                {"source": self.source, "counts": dict(sorted(self.counts.items()))}, f, ensure_ascii=False, indent=0
            )
            f.write("\n")


def main():
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    hits = Hits(sys.argv[1])
    for term in sys.argv[2:]:
        print(f"{hits[term]:>12} {term}")
    hits.save()


if __name__ == "__main__":
    main()
