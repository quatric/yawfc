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
import collections
import csv
import glob
import os
import re
import struct
import sys

from wfc_dump import lz_decompress, wad_contents

STR = re.compile(rb"[\x20-\x7e]{4,}")
GSBLOB = re.compile(r"([A-Za-z]{20})([0-9a-f]{32})([A-Za-z0-9_]*)")
SECRET = re.compile(r"[A-Za-z0-9]{6}")
GSLOOSE = re.compile(r"[A-Za-z]{20}")
NEAR = 0x200
try:
    WORDS = {w.strip().lower() for w in open("/usr/share/dict/words")}
except OSError:
    WORDS = set()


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
    elif not gs and b"nintendowifi.net" not in blob.lower():
        names = {}  # PC gamenames ("avatar", "elements") match ordinary strings in games without Wi-Fi code
    loose = {s for _, s in strings if GSLOOSE.fullmatch(s) and mixed(s) and len(set(s)) >= 10} - set(gs)
    low = blob.lower()
    return {
        "names": names, "gs": gs, "gs_loose": loose, "sake_names": sake_names([s for _, s in strings]),
        "sake": b"sakestorageserver" in low or b"sake.gs." in low,
        "gamestats": b"gamestats" in low,
        "wfc": b"nintendowifi.net" in low,
    }


# Sake tables: the game's table and field names sit as plain strings around its Sake field lists and
# filters; SDK vocabulary (SOAP actions, value types, errors), C++ class names and numbered assets are dropped.
SAKE_FIELDS = {"recordid", "ownerid", "num_ratings", "average_rating", "my_rating", "fileid", "gameid", "tableid",
               "filter", "sort"}
SAKE_ANCHOR = re.compile(r"\b(ownerid|recordid|num_ratings|average_rating)\b|\b(ASC|DESC)$|^\[SakeStorage\]|^tbl[A-Z]")
SAKE_SDK = re.compile(r"^(Get|Create|Update|Delete|Rate|Search|Submit|Set)[A-Z]|(Response|Result|Values?|Invalid)$"
                      r"|^C[A-Z][a-z]|\d$|^(ns1|secretKey|loginTicket|cacheFlag|targetfilter|NotOwned|NotRateable"
                      r"|numRatings|averageRating|limitPerOwner|numOwned|fields|records|values|queryid|https?|int|responseCode)$")
IDENT = re.compile(r"[A-Za-z][A-Za-z0-9_]{2,31}")
SAKE_WINDOW = 6  # strings either side of an anchor; tuned so every table yawfc knows is found


def sake_names(strings):
    """Likely Sake table and field names, in binary order."""
    out = {}
    for k, s in enumerate(strings):
        if s in SAKE_FIELDS or SAKE_ANCHOR.search(s):
            for t in strings[max(0, k - SAKE_WINDOW):k + SAKE_WINDOW + 1]:
                if IDENT.fullmatch(t) and t not in SAKE_FIELDS and t.lower() not in WORDS and not SAKE_SDK.search(t):
                    out[t] = None
    return list(out)


MAX_ID = 4000  # game IDs are 4-digit; game_list.tsv tops out at 3300
ID_ANCHOR = re.compile(rb"Gdb|[Ss]ake|SAKE")
ARM9_BASES = (0x02000000, 0x02004000)  # DS, DSi
RAM = (0x02000000, 0x02400000)


def load_base(b):
    """RAM address an overlay was linked for (the dump keeps no overlay table): the base under which the
    most of its pointers land on the start of one of its own strings. Candidates come from a sampled vote,
    the winner from a full count."""
    starts = [m.start() for m in re.finditer(rb"(?<=\0)[\x20-\x7e]{4,}\0", b)]
    ptrs = [w for w in struct.unpack_from(f"<{len(b) // 4}I", b) if RAM[0] <= w < RAM[1]]
    if not starts or not ptrs:
        return None
    sample = starts[::max(1, len(starts) // 300)]
    votes = collections.Counter(w - s for w in ptrs[::max(1, len(ptrs) // 20000)] for s in sample)
    starts = set(starts)
    score = {base: sum(w - base in starts for w in ptrs) for base, _ in votes.most_common(10)}
    base = max(score, key=score.get)
    return base if score[base] >= 3 else None


def ds_gameid_hints(files, gamenames, secrets, taken):
    """DS game ID: the ID sits as a literal-pool word next to the arguments of the DWC/Sake init call,
    i.e. a pointer to the gamename, the secret key or a Gdb/Sake log string. Pointers are resolved
    against the ARM9 and every overlay (at its inferred load address); IDs of other games are dropped."""
    ranges = []  # (ram start, data) per code file
    for name, b in files.items():
        if name == "arm9.bin":
            ranges += [(base, b) for base in ARM9_BASES]
        elif name.startswith("overlay9_") and (base := load_base(b)) is not None:
            ranges.append((base, b))

    def anchor(p):
        for base, b in ranges:
            if base <= p < base + len(b):
                m = STR.match(b, p - base)
                if m and (p - base == 0 or not 0x20 <= b[p - base - 1] <= 0x7E):
                    s = m.group()
                    if s.decode() in gamenames or s.decode() in secrets or ID_ANCHOR.search(s):
                        return True
        return False

    out = {}
    for name, b in sorted(files.items()):
        if not name.endswith(".bin"):
            continue
        words = struct.unpack_from(f"<{len(b) // 4}I", b)
        for i, v in enumerate(words):
            if 1000 <= v <= MAX_ID and v not in taken:
                near = [abs(j - i) for j in range(max(0, i - 4), min(len(words), i + 5))
                        if RAM[0] <= words[j] < RAM[1] and anchor(words[j])]
                if near:
                    out[v] = min(min(near), out.get(v, 9))
    return sorted(out, key=out.get)  # closest to an anchor first


def units(root, ckey):
    """(unit, all code concatenated, {file name: data}) per game folder or WAD."""
    for d, dirs, files in os.walk(root):
        dirs[:] = [x for x in dirs if not x.startswith(".")]
        code = sorted(f for f in files if f.lower().endswith((".bin", ".dol", ".rel", ".rso", ".sel", ".elf")))
        if code:
            parts = {f: open(os.path.join(d, f), "rb").read() for f in code}
            yield os.path.relpath(d, root), b"\0".join(parts.values()), parts
        for f in sorted(files):
            if f.endswith(".wad") and ckey:
                try:
                    # WiiWare often LZ-compresses its main DOL inside the WAD
                    parts = [lz_decompress(c) or c for _, c in wad_contents(open(os.path.join(d, f), "rb").read(), ckey)]
                except Exception as e:
                    print(f"{f}: WAD error {e!r}", file=sys.stderr)
                    continue
                yield os.path.join(os.path.relpath(d, root), f), b"\0".join(parts), {}


def known_tables(repo):
    """gamename -> set of table ids yawfc already defines ("game/table" keys in sake/*.go)."""
    out = collections.defaultdict(set)
    for f in glob.glob(os.path.join(repo, "sake", "*.go")):
        for g, t in re.findall(r'"([A-Za-z0-9]+)/([A-Za-z0-9_]+)"', open(f, encoding="utf-8").read()):
            out[g].add(t)
    return out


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
    all_ids = {int(r[2]) for r in rows if r[2]}
    tables = known_tables(os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))

    secrets = {r[3] for r in rows if r[3]}
    report = []
    chk = {"secret": [0, 0], "gskey": [0, 0], "table": [0, 0], "DS gameid": [0, 0]}
    for unit, blob, files in units(a.bins, ckey):
        r = scan(blob, games)
        if not (r["names"] or r["wfc"] or r["gs"]):
            continue
        new_gs = {k: n for k, n in r["gs"].items() if k not in known_gs}
        loose = sorted(r["gs_loose"] - known_gs)
        sake = ",".join(r["sake_names"])
        if not r["names"]:
            status = "UNKNOWN_GAMENAME" + (" NEW_GSKEY" if new_gs else "")
            hints = ds_gameid_hints(files, games, secrets, all_ids) if r["sake"] else []
            report.append([unit, ",".join(sorted(set(new_gs.values()) - {""})), "", r["sake"], r["gamestats"],
                           "", "", "", ",".join(sorted(new_gs)), ",".join(loose), "", hints, sake, status])
            continue
        for name, cands in sorted(r["names"].items()):
            row = games[name]
            secret, gskey = row[3], row[5][:20]
            gid = int(row[2]) if row[2] else None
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
            ids = ds_gameid_hints(files, games, secrets, all_ids - {gid}) if r["sake"] else []
            for t in tables.get(name, ()):
                chk["table"][1] += 1
                chk["table"][0] += t in r["sake_names"]
            if r["sake_names"] and name not in tables and r["sake"]:
                status.append("NEW_TABLES")
            report.append([unit, name, row[0], r["sake"], r["gamestats"], secret, ",".join(sorted(cands)), gskey,
                           ",".join(mine), ",".join(loose) if not gskey else "", row[2], ids, sake,
                           " ".join(status)])

    # a value hinted in 3+ different games is an SDK constant next to the same Gdb strings, not an ID
    seen = collections.defaultdict(set)
    for r in report:
        for v in r[11]:
            seen[v].add(r[1] or r[0])
    for r in report:
        r[11] = [v for v in r[11] if len(seen[v]) < 3]
        if r[10] and r[0].startswith(("ds", "dsi")):
            chk["DS gameid"][1] += r[3] is True
            chk["DS gameid"][0] += r[3] is True and int(r[10]) in r[11]
        elif r[1] and not r[10] and r[11]:
            r[-1] = (r[-1] + " NEW_GAMEID").strip()
        r[11] = ",".join(map(str, r[11]))

    with open(a.out, "w", newline="") as o:
        w = csv.writer(o, delimiter="\t")
        w.writerow(["unit", "gamename", "title", "sake_url", "gamestats_url", "tsv_secret", "secret_candidates",
                    "tsv_gskey", "gskey_candidates", "gskey_loose", "tsv_gameid", "gameid_hints_ds", "sake_names",
                    "status"])
        w.writerows(report)
    new = [r for r in report if "NEW" in r[-1] or "UNKNOWN" in r[-1]]
    for r in new:
        print("\t".join(map(str, [r[-1], r[1], r[0], r[6], r[8], r[11], r[12][:120]])))
    print(f"\n{len(report)} WFC hits, {len(new)} with new/unknown keys -> {a.out}", file=sys.stderr)
    for k, (hit, n) in chk.items():
        if n:
            print(f"self-check: {hit}/{n} known {k}s rediscovered", file=sys.stderr)


if __name__ == "__main__":
    main()
