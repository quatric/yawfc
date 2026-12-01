#!/usr/bin/env python3
"""Scan the code dumped by wfc_dump.py for Sake secret keys and gamestats keys that game_list.tsv
does not have yet.

Each game folder (ARM9 + overlays + ARM9i, or DOL + RELs) or WiiWare WAD is scanned as one unit.
- Gamestats keys: 20 letters + 32 hex digits (+ gamename), as stored by the DWC ranking code;
  loose fallback: 20-letter mixed-case strings.
- Sake/DWC secret keys: 6-char alphanumeric literals next to a known gamename.
Known keys found again are counted as a check that the heuristics still work.

  python3 tools/wfc_keyscan.py /Volumes/SSD/larsen/wfc-research/wfc_bins --common-key common-key.bin
"""
import argparse
import csv
import os
import re
import struct
import sys

from Crypto.Cipher import AES

from wfc_dump import title_key

STR = re.compile(rb"[\x20-\x7e]{4,}")
GSBLOB = re.compile(r"([A-Za-z]{20})([0-9a-f]{32})([A-Za-z0-9_]*)")
SECRET = re.compile(r"[A-Za-z0-9]{6}")
GSLOOSE = re.compile(r"[A-Za-z]{20}")
NEAR = 0x200
try:
    WORDS = {w.strip().lower() for w in open("/usr/share/dict/words")}
except OSError:
    WORDS = set()


def wad_contents(data, ckey):
    hdr, _, _, cert, _, tik, tmd = struct.unpack_from(">IHHIIII", data, 0)
    up = lambda x: (x + 0x3F) & ~0x3F
    tik_off = up(hdr) + up(cert)
    tmd_off = tik_off + up(tik)
    tkey = title_key(data[tik_off:tik_off + tik], ckey)
    m = data[tmd_off:tmd_off + tmd]
    pos = tmd_off + up(tmd)
    for i in range(struct.unpack_from(">H", m, 0x1DE)[0]):
        _, idx, _, size = struct.unpack_from(">IHHQ", m, 0x1E4 + i * 36)
        enc = data[pos:pos + ((size + 15) & ~15)]
        yield AES.new(tkey, AES.MODE_CBC, struct.pack(">H", idx) + bytes(14)).decrypt(enc)[:size]
        pos += up(size)


def mixed(s, n=6):
    return sum(c.isupper() for c in s) >= n and sum(c.islower() for c in s) >= n


def scan(blob, games):
    strings = [(m.start(), m.group().decode()) for m in STR.finditer(blob)]
    names = {}
    gs = {}  # key -> gamename glued after it ("" if none)
    for o, s in strings:
        for m in GSBLOB.finditer(s):
            if not mixed(m.group(1), 4) or len(set(m.group(1))) < 10:  # all 285 known keys have >= 12
                continue
            gs[m.group(1)] = m.group(3)
            if m.group(3) in games:
                names.setdefault(m.group(3), set())
        if s in games and s.lower() not in WORDS and len(set(s)) > 2:  # "aaaaa" is a real gamename and filler
            near = {t for p, t in strings if abs(p - o) <= NEAR and t != s and SECRET.fullmatch(t)
                    and t.lower() not in WORDS}
            names.setdefault(s, set()).update(near)
    # a gamename confirmed by its known secret or a gamestats blob outranks stray string matches
    confirmed = {n for n, c in names.items() if games[n][3] in c or n in gs.values()}
    if confirmed:
        names = {n: c for n, c in names.items() if n in confirmed}
    loose = {s for _, s in strings if GSLOOSE.fullmatch(s) and mixed(s) and len(set(s)) >= 10} - set(gs)
    low = blob.lower()
    return {
        "names": names, "gs": gs, "gs_loose": loose,
        "sake": b"sakestorageserver" in low or b"sake.gs." in low,
        "gamestats": b"gamestats" in low,
        "wfc": b"nintendowifi.net" in low,
    }


def units(root, ckey):
    for d, dirs, files in os.walk(root):
        dirs[:] = [x for x in dirs if not x.startswith(".")]
        code = sorted(f for f in files if f.lower().endswith((".bin", ".dol", ".rel", ".rso", ".sel")))
        if code:
            yield os.path.relpath(d, root), b"\0".join(open(os.path.join(d, f), "rb").read() for f in code)
        for f in sorted(files):
            if f.endswith(".wad") and ckey:
                try:
                    yield os.path.join(os.path.relpath(d, root), f), b"\0".join(
                        wad_contents(open(os.path.join(d, f), "rb").read(), ckey))
                except Exception as e:
                    print(f"{f}: WAD error {e!r}", file=sys.stderr)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("bins", help="wfc_bins folder made by wfc_dump.py")
    ap.add_argument("--tsv", default=os.path.join(os.path.dirname(__file__), "..", "game_list.tsv"))
    ap.add_argument("--common-key", help="16-byte Wii common key (needed for .wad)")
    ap.add_argument("--korean-key", help="16-byte Wii Korean common key (Korean .wad)")
    ap.add_argument("-o", "--out", default="keyscan.tsv")
    a = ap.parse_args()
    ckey = [open(k, "rb").read(16) if k else None for k in (a.common_key, a.korean_key)] if a.common_key else None
    rows = list(csv.reader(open(a.tsv, encoding="utf-8"), delimiter="\t"))
    games = {r[1]: r for r in rows if len(r[1]) >= 4}
    known_gs = {r[5][:20] for r in rows if r[5]}

    report = []
    chk = {"secret": [0, 0], "gskey": [0, 0]}
    for unit, blob in units(a.bins, ckey):
        r = scan(blob, games)
        if not (r["names"] or r["wfc"] or r["gs"]):
            continue
        new_gs = {k: n for k, n in r["gs"].items() if k not in known_gs}
        loose = sorted(r["gs_loose"] - known_gs)
        if not r["names"]:
            status = "UNKNOWN_GAMENAME" + (" NEW_GSKEY" if new_gs else "")
            report.append([unit, ",".join(sorted(set(new_gs.values()) - {""})), "", r["sake"], r["gamestats"],
                           "", "", "", ",".join(sorted(new_gs)), ",".join(loose), status])
            continue
        for name, cands in sorted(r["names"].items()):
            row = games[name]
            secret, gskey = row[3], row[5][:20]
            status = []
            if secret:
                chk["secret"][1] += 1
                chk["secret"][0] += secret in cands
            elif cands:
                status.append("NEW_SECRET")
            if gskey:
                chk["gskey"][1] += 1
                chk["gskey"][0] += gskey in r["gs"] or gskey in r["gs_loose"]
            mine = [k for k, n in new_gs.items() if n in ("", name)]
            if not gskey and mine:
                status.append("NEW_GSKEY")
            report.append([unit, name, row[0], r["sake"], r["gamestats"], secret, ",".join(sorted(cands)), gskey,
                           ",".join(mine), ",".join(loose) if not gskey else "", " ".join(status)])

    with open(a.out, "w", newline="") as o:
        w = csv.writer(o, delimiter="\t")
        w.writerow(["unit", "gamename", "title", "sake_url", "gamestats_url", "tsv_secret", "secret_candidates",
                    "tsv_gskey", "gskey_candidates", "gskey_loose", "status"])
        w.writerows(report)
    new = [r for r in report if "NEW" in r[-1] or "UNKNOWN" in r[-1]]
    for r in new:
        print("\t".join(map(str, [r[-1], r[1], r[0], r[6], r[8], r[9]])))
    print(f"\n{len(report)} WFC hits, {len(new)} with new/unknown keys -> {a.out}", file=sys.stderr)
    for k, (hit, n) in chk.items():
        if n:
            print(f"self-check: {hit}/{n} known {k}s rediscovered", file=sys.stderr)


if __name__ == "__main__":
    main()
