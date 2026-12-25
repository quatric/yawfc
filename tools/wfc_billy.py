#!/usr/bin/env python3
"""Add a "billy" column to keyscan.tsv: how many files Billy's DLS1 (dls1.wiimmfi.de) already has for each game.

  python3 tools/wfc_billy.py /Volumes/SSD/NintendoBinaries [keyscan.tsv]

The game code is the one in dls1_login (CODE:password,...); when the login has none ("?:password") it is the disc's
own code (header.bin of a DS game, boot.bin of a Wii disc). The value is "CODE=n,..." or "-" when there is none.
"""

import base64
import csv
import os
import sys
import urllib.parse
import urllib.request


def enc(s):
    return base64.b64encode(s.encode()).decode().translate(str.maketrans("+/=", ".-*"))


def count(gamecd, wii):
    body = urllib.parse.urlencode(
        {
            k: enc(v)
            for k, v in {"action": "count", "gamecd": gamecd, "passwd": "x", "unitcd": "1" if wii else "0"}.items()
        }
    )
    req = urllib.request.Request("http://services.billy.wales/download", body.encode(), {"Host": "dls1.wiimmfi.de"})
    for _ in range(3):
        try:
            return int(urllib.request.urlopen(req, timeout=30).read().strip() or 0)
        except Exception as e:
            err = e
    raise SystemExit(f"{gamecd}: {err!r}")


def disc_code(root, unit):
    d = os.path.join(root, unit)
    for f, off in (("header.bin", 0xC), ("boot.bin", 0)):
        try:
            return open(os.path.join(d, f), "rb").read(off + 4)[off : off + 4].decode("ascii")
        except OSError:
            pass


def main():
    root = sys.argv[1]
    path = sys.argv[2] if len(sys.argv) > 2 else "keyscan.tsv"
    rows = list(csv.reader(open(path, encoding="utf-8"), delimiter="\t"))
    head = rows[0]
    if "billy" not in head:
        head.append("billy")
    billy_col = head.index("billy")
    cache = {}
    for r in rows[1:]:
        r += [""] * (len(head) - len(r))
        if r[4] != "True":
            continue
        out = []
        for login in filter(None, r[5].split(",")):
            code = login.split(":")[0]
            if code == "?":
                code = disc_code(root, r[0])
            if not code:
                continue
            wii = code.startswith("RVL-") or r[0].split("/")[0] in ("wii", "wiiware", "wad")
            if wii and not code.startswith("RVL-"):
                code = "RVL-" + code
            if code not in cache:
                cache[code] = count(code, wii)
            out.append(f"{code}={cache[code]}")
        if not r[5]:
            code = disc_code(root, r[0])
            if code:
                wii = r[0].split("/")[0] in ("wii", "wiiware", "wad")
                code = "RVL-" + code if wii else code
                cache.setdefault(code, count(code, wii))
                out.append(f"{code}={cache[code]}")
        r[billy_col] = ",".join(out) if any(not o.endswith("=0") for o in out) else "-"
    with open(path, "w", newline="", encoding="utf-8") as o:
        csv.writer(o, delimiter="\t").writerows(rows)
    have = sum(1 for r in rows[1:] if r[billy_col] not in ("", "-"))
    dls = sum(1 for r in rows[1:] if r[4] == "True")
    print(f"{have} of {dls} games with the DLS1 client have files on Billy's server -> {path}")


if __name__ == "__main__":
    main()
