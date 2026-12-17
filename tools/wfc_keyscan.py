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

from wfc_dump import is_code, is_dol, unwrap, wad_contents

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


GN_SUFFIX = re.compile(r"(ds|dsi|wii|dsam|wiiam|wiiw|wiiware)$")
GN_SHAPE = re.compile(r"[A-Za-z0-9]{3,24}(ds|dsi|wii|dsam|wiiam|wiiw|wiiware)")
PAIR_GAP = 400  # bytes between the gamename and secret literals (known pairs: 8-324)


def gamename_like(g):
    """Shaped like a DS/Wii gamename: platform suffix, a lowercase run before it, not a (plural) word,
    not camelCase, not OpenSSL's "rsadsi". Rejects 7 of the 730 DS/Wii gamenames in game_list.tsv."""
    pre = GN_SUFFIX.sub("", g)
    return bool(
        GN_SHAPE.fullmatch(g)
        and re.search(r"[a-z]{3}", pre)
        and not re.search(r"[a-z][A-Z][a-z]", pre)
        and g.lower() not in WORDS | {"rsadsi"}
        and not (g.endswith("s") and g.lower()[:-1] in WORDS)
    )


def secret_like(t, close=False):
    """6 letters/digits with an uppercase letter plus a lowercase letter or digit (94% of known secrets);
    lowercase + 2 digits ("lq8to9") only when right next to the gamename."""
    if not SECRET.fullmatch(t) or t.lower() in WORDS:
        return False
    if any(c.isupper() for c in t):
        return any(c.islower() or c.isdigit() for c in t)
    return close and sum(c.isdigit() for c in t) >= 2 and any(c.isalpha() for c in t)


def name_secret_pairs(strings):
    """(gamename, secret) pairs found without game_list.tsv: DWC init's two literals sit close together
    ("mariokartds\0yeJ3x8"). A gamename takes its nearest secret-shaped string when the next one is at
    least twice as far; a secret claimed by two gamenames is dropped (tables of random strings)."""
    pairs = set()
    for k, (o, g) in enumerate(strings):
        if gamename_like(g):
            near = sorted(
                (abs(p - o), t)
                for p, t in strings[max(0, k - 8) : k + 9]
                if abs(p - o) <= PAIR_GAP and secret_like(t, abs(p - o) <= 16)
            )
            if near and (len(near) == 1 or near[1][0] >= 2 * near[0][0]):
                pairs.add((g, near[0][1]))
    by_s = collections.Counter(t for _, t in pairs)
    return {(g, t) for g, t in pairs if by_s[t] == 1}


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
            near = {
                t
                for p, t in strings
                if abs(p - o) <= NEAR and t != s and SECRET.fullmatch(t) and t.lower() not in WORDS
            }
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
        "names": names,
        "gs": gs,
        "gs_loose": loose,
        "sake_names": sake_names([s for _, s in strings]),
        "pairs": name_secret_pairs(strings) if b"nintendowifi.net" in blob.lower() else set(),
        "sake": b"sakestorageserver" in low or b"sake.gs." in low,
        "gamestats": net_info(blob)["gamestats"] or ("url" if b"gamestats" in low else ""),
        "wfc": b"nintendowifi.net" in low,
    }


# ---------- network report: every game, Wi-Fi Connection or not ----------

TLD = re.compile(rb"\.(?:com|net|org|jp|uk|de|fr|eu|live|online|io|kr|cc|tv|us|biz)(?![A-Za-z0-9-])")
HOSTCHARS = set(b"abcdefghijklmnopqrstuvwxyz0123456789-.%")
# certificate authorities, XML namespaces, middleware vendors' sites and Nintendo's own WFC/shop hosts
NOT_SERVERS = {
    "nintendowifi.net",
    "nintendo.com",
    "nintendo.co.jp",
    "nintendo.net",
    "wii.com",
    "broadon.com",
    "thawte.com",
    "entrust.net",
    "ntrust.net",
    "verisign.com",
    "xmlsoap.org",
    "w3.org",
    "purl.org",
    "voicexml.org",
    "wapforum.org",
    "collada.org",
    "gamespy.com",
    "gamespy.net",
    "avok.com",
    "havok.com",
    "decuma.com",
    "continuousphysics.com",
    "macromedia.com",
    "adobe.com",
    "lua.org",
    "ua.org",
    "nowhere.com",
    "microsoft.com",
    "netscape.com",
    "apple.com",
    "ibm.com",
    "winimage.com",
    "go-mono.com",
    "mono-project.com",
    "speex.org",
    "xiph.org",
    "openssl.org",
    "python.org",
    "freetype.org",
    "scummvm.org",
    "cambridge.org",
    "iph.org",
    "nintendowifi.com",
    "%s.com",
}
GS_TCP = re.compile(rb"\\[gs]etpdr\\")  # replies the TCP gamestats (gstats persist) client parses
GS_HTTP = re.compile(rb"/web/client/|/pick\.asp")  # the HTTP gamestats client's pages
DLS1 = b"https://%s/download"  # DWC_Nd (DLS1 download server) URL; the host comes from the SVL token
LETTER = re.compile(rb"(?:letter|thumbnail)[A-Za-z0-9_]*_LZ\.bin|LetterForm/")
# DLS1 login: DWC_NdInitAsync(cb, gamecd, passwd). The literals sit together: the game code (or "RVL-" code), then a
# 16-character password (WarioWare D.I.Y. Showcase: 8) drawn without look-alike characters (0 1 l I O o).
DLS1_STR = re.compile(rb"(?<=\0)[\x21-\x7e]{4,16}(?=\0)")
DLS1_CODE = re.compile(r"(?:RVL-)?[A-Z0-9]{4}")
DLS1_PW = re.compile(r"[A-HJ-NP-Za-km-z2-9]{8}|[A-HJ-NP-Za-km-z2-9]{16}")


def dls1_password(s):
    return DLS1_PW.fullmatch(s) and re.search("[A-Z]", s) and re.search("[a-z]", s) and re.search("[2-9]", s)


def symbol_like(s):
    """Two words (SetBG2asAffine, Spe2Game2FreeReg): a symbol name, not a lone password. Only for lone ones: real
    passwords can look like this too (DQIX Japan's 5DKazhJUeXPkfwv9), but next to a game code they are certain."""
    return len(re.findall("[A-Z][a-z]{2,}|[a-z]{4,}", s)) >= 2


def dls1_logins(blob):
    """gamecd:passwd pairs the game logs in to DLS1 with; when there are none, "?:passwd" for each lone 16-character
    password (DS games that take the game code from the ROM header)."""
    ss = [(m.start(), m.group().decode()) for m in DLS1_STR.finditer(blob)]
    pairs, lone = set(), set()
    for i, (o, s) in enumerate(ss):
        if dls1_password(s) and len(s) == 16 and not symbol_like(s):
            lone.add(s)
        if DLS1_CODE.fullmatch(s) and s != "NONE":
            prev = o
            for o2, t in ss[i + 1 : i + 3]:  # release and debug passwords can follow one code (And-Kensaku)
                if o2 - prev >= 48 or not (
                    dls1_password(t) and (len(t) == 16 or s.startswith("RVL-")) and s[-4:] not in t
                ):
                    break
                pairs.add(f"{s}:{t}")
                prev = o2
    return sorted(pairs) if pairs else sorted("?:" + p for p in lone)


def hosts(blob):
    """Server-looking host names (a.b.tld) in the code, minus NOT_SERVERS."""
    out = set()
    for m in TLD.finditer(blob):
        i = m.start()
        while i > 0 and blob[i - 1] in HOSTCHARS:
            i -= 1
        h = blob[i : m.end()].strip(b".-").decode()
        reg = ".".join(h.split(".")[-3 if h.endswith((".co.uk", ".co.jp", ".ne.jp")) else -2 :])
        if "." in h[:-4] and len(h) < 80 and reg not in NOT_SERVERS and len(reg.split(".")[0]) >= 3:
            out.add(h)
    return out


def net_info(blob):
    """Which servers a game talks to: WFC, gamestats over TCP and/or HTTP, the Message Board letterform
    (Mario Kart Wii's letter_LZ.bin / thumbnail_LZ.bin), the DLS1 download server and every other host name."""
    gs = "+".join(k for k, r in (("tcp", GS_TCP), ("http", GS_HTTP)) if r.search(blob))
    return {
        "wfc": b"nintendowifi.net" in blob,
        "gamestats": gs,
        "letterform": bool(LETTER.search(blob)),
        "dls1": DLS1 in blob,
        "dls1_login": dls1_logins(blob) if DLS1 in blob else [],
        "hosts": sorted(hosts(blob)),
    }


# Sake tables: the game's table and field names sit as plain strings around its Sake field lists and
# filters; SDK vocabulary (SOAP actions, value types, errors), C++ class names and numbered assets are dropped.
SAKE_FIELDS = {
    "recordid",
    "ownerid",
    "num_ratings",
    "average_rating",
    "my_rating",
    "fileid",
    "gameid",
    "tableid",
    "filter",
    "sort",
}
SAKE_ANCHOR = re.compile(r"\b(ownerid|recordid|num_ratings|average_rating)\b|\b(ASC|DESC)$|^\[SakeStorage\]|^tbl[A-Z]")
SAKE_SDK = re.compile(
    r"^(Get|Create|Update|Delete|Rate|Search|Submit|Set)[A-Z]|(Response|Result|Values?|Invalid)$"
    r"|^C[A-Z][a-z]|\d$|^(ns1|secretKey|loginTicket|cacheFlag|targetfilter|NotOwned|NotRateable"
    r"|numRatings|averageRating|limitPerOwner|numOwned|fields|records|values|queryid|https?|int|responseCode)$"
)
IDENT = re.compile(r"[A-Za-z][A-Za-z0-9_]{2,31}")
SAKE_WINDOW = 6  # strings either side of an anchor; tuned so every table yawfc knows is found


def sake_names(strings):
    """Likely Sake table and field names, in binary order."""
    out = {}
    for k, s in enumerate(strings):
        if s in SAKE_FIELDS or SAKE_ANCHOR.search(s):
            for t in strings[max(0, k - SAKE_WINDOW) : k + SAKE_WINDOW + 1]:
                if IDENT.fullmatch(t) and t not in SAKE_FIELDS and t.lower() not in WORDS and not SAKE_SDK.search(t):
                    out[t] = None
    return list(out)


MAX_ID = 4000  # game IDs are 4-digit; game_list.tsv tops out at 3300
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
    sample = starts[:: max(1, len(starts) // 300)]
    votes = collections.Counter(w - s for w in ptrs[:: max(1, len(ptrs) // 20000)] for s in sample)
    starts = set(starts)
    score = {base: sum(w - base in starts for w in ptrs) for base, _ in votes.most_common(10)}
    base = max(score, key=score.get)
    return base if score[base] >= 3 else None


DS_LIB = re.compile(rb"Gdb|Tbl|[Ss]ake|SAKE")


def _ds_loaders(b, at):
    """(offset, thumb?) of instructions that load the literal-pool word at file offset `at`."""
    for o in range(max(0, at - 4096) & ~3, at, 4):  # ARM ldr rd,[pc,#+-imm12]
        w = struct.unpack_from("<I", b, o)[0]
        if w & 0x0F7F0000 == 0x051F0000 and o + 8 + (w & 0xFFF if w & 0x800000 else -(w & 0xFFF)) == at:
            yield o, False
    for o in range(max(0, at - 1024), at, 2):  # Thumb ldr rd,[pc,#imm8*4]
        h = struct.unpack_from("<H", b, o)[0]
        if h >> 11 == 9 and ((o + 4) & ~3) + (h & 0xFF) * 4 == at:
            yield o, True


def _ds_next_bl(b, o, thumb):
    """File-relative branch distance of the first bl/blx after offset o, or None."""
    if thumb:
        for p in range(o + 2, min(len(b) - 2, o + 26), 2):
            h1, h2 = struct.unpack_from("<HH", b, p)
            if h1 >> 11 == 0x1E and h2 >> 11 in (0x1F, 0x1D):
                off = (h1 & 0x7FF) << 12 | (h2 & 0x7FF) << 1
                return p + 4 + (off - (1 << 23) if off & 1 << 22 else off) - o
    else:
        for p in range(o + 4, min(len(b) - 4, o + 52), 4):
            w = struct.unpack_from("<I", b, p)[0]
            if w & 0x0F000000 == 0x0B000000 or w >> 25 == 0x7D:  # bl / blx imm
                off = (w & 0xFFFFFF) << 2
                return p + 8 + (off - (1 << 26) if off & 1 << 25 else off) + (w >> 23 & 2 if w >> 25 == 0x7D else 0) - o
    return None


def ds_gameid_hints(files, gamenames, secrets, taken, sake=()):
    """DS game ID: a 4-digit literal-pool word that either sits next to a pointer to the gamename, the
    secret key, a Gdb/Tbl/Sake string or one of the game's Sake table/field/filter names, or is loaded
    right before a call into code that references Gdb/Tbl/Sake strings (`ldr r0,=ID; bl
    DWC_GdbInitialize`). Pointers resolve against the ARM9 and every overlay at its inferred load
    address; other games' IDs are dropped."""
    ranges = []  # (ram start, name) per code file
    for name, b in files.items():
        if name == "arm9.bin":
            ranges += [(base, name) for base in ARM9_BASES]
        elif name.startswith("overlay9_") and (base := load_base(b)) is not None:
            ranges.append((base, name))
    sake = set(sake)

    def string(p):
        for base, n in ranges:
            b = files[n]
            if base <= p < base + len(b) and (p == base or not 0x20 <= b[p - base - 1] <= 0x7E):
                if m := STR.match(b, p - base):
                    return m.group()
        return None

    def anchor(s):
        return s and (s.decode() in gamenames or s.decode() in secrets or s.decode() in sake or DS_LIB.search(s))

    def calls_lib(name, at):
        for base, n in ranges:
            if n != name:
                continue
            for o, thumb in _ds_loaders(files[n], at):
                if (d := _ds_next_bl(files[n], o, thumb)) is None:
                    continue
                tgt = base + o + d  # callee address; its code and literal pool follow
                for b2base, n2 in ranges:
                    b2 = files[n2]
                    if b2base <= tgt < b2base + len(b2):
                        t = tgt - b2base & ~3
                        for w in struct.unpack_from(f"<{min(512, (len(b2) - t) // 4)}I", b2, t):
                            if RAM[0] <= w < RAM[1] and (s := string(w)) and DS_LIB.search(s):
                                return True
        return False

    out = {}
    for name, b in sorted(files.items()):
        if not name.endswith(".bin"):
            continue
        words = struct.unpack_from(f"<{len(b) // 4}I", b)
        for i, v in enumerate(words):
            if not 1000 <= v <= MAX_ID or v in taken:
                continue
            near = [
                abs(j - i)
                for j in range(max(0, i - 4), min(len(words), i + 5))
                if RAM[0] <= words[j] < RAM[1] and anchor(string(words[j]))
            ]
            if near:
                out[v] = min(min(near), out.get(v, 9))
            elif v not in out and calls_lib(name, i * 4):
                out[v] = 5
    return sorted(out, key=out.get)  # strongest evidence first


# ---------- Wii game ID ----------
# The ID is an immediate (`li rX,ID`) in game code that calls into DWC's Sake wrapper, which logs with
# "Gdb[%d]" (later SDKs) or "Tbl[%d]" (Mario Kart Wii, Brawl). Values whose own function already
# references those strings are the library's line numbers and error codes, not the ID.
WII_LIB = re.compile(r"Gdb\[%d\]|Tbl\[%d\]|DWC_?Gdb|DWC_?Tbl")
BLR, STWU_R1 = 0x4E800020, 0x94210000


def _sx(v):
    return v - 0x10000 if v & 0x8000 else v


class Dol:
    def __init__(self, b):
        self.b = b
        self.secs = [
            (o, a, z)
            for o, a, z in zip(
                struct.unpack_from(">18I", b, 0),
                struct.unpack_from(">18I", b, 0x48),
                struct.unpack_from(">18I", b, 0x90),
            )
            if z
        ]
        self.w = struct.unpack_from(f">{len(b) // 4}I", b)
        self.sda = {}  # r2 / r13 small-data bases, set by __init_registers with lis + ori
        for i in range(min(len(self.w) - 1, 0x4000)):
            for reg in (2, 13):
                if self.w[i] >> 16 == 0x3C00 | reg << 5 and self.w[i + 1] >> 16 == 0x6000 | reg << 5 | reg:
                    self.sda[reg] = (self.w[i] & 0xFFFF) << 16 | self.w[i + 1] & 0xFFFF

    def off(self, a):
        return next((o + a - ad for o, ad, z in self.secs if ad <= a < ad + z), None)

    def addr(self, off):
        return next((ad + off - o for o, ad, z in self.secs if o <= off < o + z), None)

    def word(self, a):
        o = self.off(a)
        return struct.unpack_from(">I", self.b, o)[0] if o is not None and o + 4 <= len(self.b) else None

    def string(self, a):
        return _str_at(self.b, self.off(a)) if a is not None else None


def _str_at(b, o):
    """The whole string a pointer lands in (compilers point into the middle of merged strings)."""
    if o is None or not 0 <= o < len(b):
        return None
    start = o
    while start > 0 and o - start < 64 and 0x20 <= b[start - 1] <= 0x7E:
        start -= 1
    m = STR.match(b, start)
    return m.group().decode() if m and m.end() > o else None


def _func(w, i):
    """Instruction range of the function around index i (prologue stwu r1 .. blr)."""
    lo = hi = i
    while lo > 0 and i - lo < 600 and w[lo] & 0xFFFF0000 != STWU_R1:
        lo -= 1
    while hi < len(w) - 1 and hi - i < 600 and w[hi] != BLR:
        hi += 1
    return lo, hi


def _dol_strings(d, lo, hi):
    """Strings a DOL function references: lis/addi pairs, r2/r13 small data and pointers loaded from them."""
    out, regs = set(), {}
    for j in range(lo, hi + 1):
        w = d.w[j]
        op, rd, ra, imm = w >> 26, w >> 21 & 31, w >> 16 & 31, w & 0xFFFF
        if op == 15 and ra == 0:
            regs[rd] = imm << 16
            continue
        base = d.sda.get(ra) if ra in (2, 13) else regs.get(ra)
        if base is None or op not in (14, 32):  # addi / lwz
            continue
        a = (base + _sx(imm)) & 0xFFFFFFFF
        for t in (a, d.word(a)) if op == 32 else (a,):
            if s := d.string(t):
                out.add(s)
    return out


def _rel_relocs(b):
    """{instruction offset: target} for a REL: a file offset for its own sections, ("dol", address) for main.dol."""
    mid, _, _, nsec, soff = struct.unpack_from(">5I", b, 0)
    secoff = [struct.unpack_from(">I", b, soff + 8 * i)[0] & ~1 for i in range(nsec)]
    imp, impsz = struct.unpack_from(">II", b, 0x28)
    out = {}
    for k in range(impsz // 8):
        m, p = struct.unpack_from(">II", b, imp + 8 * k)
        pos = None
        while p + 8 <= len(b):
            step, typ, sec, add = struct.unpack_from(">HBBI", b, p)
            p += 8
            if typ == 203:  # R_DOLPHIN_END
                break
            if typ == 202:  # R_DOLPHIN_SECTION
                pos = secoff[sec] if sec < nsec else None
                continue
            if pos is None:
                continue
            pos += step
            if typ != 201:  # R_DOLPHIN_NOP only advances
                out[pos & ~3] = ("dol", add) if m == 0 else (secoff[sec] + add if m == mid and sec < nsec else None)
    return out


def _callee_strings(d, a, depth, seen):
    o = d.off(a) if a else None
    if o is None or a in seen:
        return set()
    seen.add(a)
    lo, hi = o // 4, o // 4
    while hi < len(d.w) - 1 and hi - lo < 800 and d.w[hi] != BLR:
        hi += 1
    out = _dol_strings(d, lo, hi)
    if depth > 1:
        for j in range(lo, hi + 1):
            if d.w[j] >> 26 == 18 and d.w[j] & 3 == 1:
                out |= _callee_strings(d, _bl_target(d, j), depth - 1, seen)
    return out


def _bl_target(d, i):
    li = d.w[i] & 0x03FFFFFC
    a = d.addr(i * 4)
    return None if a is None else (a + li - (0x04000000 if li & 0x02000000 else 0)) & 0xFFFFFFFF


def wii_gameid_hints(files, gamenames, secrets, taken):
    """Wii game ID: `li rX,ID` (1000-4000, no other game's ID) in a function that references the gamename
    or secret key, or that calls (up to 3 levels) into DWC's Gdb/Tbl code; most frequent first."""
    if "main.dol" not in files:
        return []
    dol = Dol(files["main.dol"])
    out = collections.Counter()
    for name, b in files.items():
        is_rel = name.lower().endswith(".rel")
        if not (is_rel or name.lower().endswith(".dol")):
            continue
        relocs = _rel_relocs(b) if is_rel else None
        d = dol if name == "main.dol" else (None if is_rel else Dol(b))
        w = d.w if d else struct.unpack_from(f">{len(b) // 4}I", b)
        for i, x in enumerate(w):
            v = x & 0xFFFF
            if x >> 26 != 14 or x >> 16 & 31 or not 1000 <= v <= MAX_ID or v in taken:
                continue
            lo, hi = _func(w, i)
            if is_rel:
                own = set()
                for j in range(lo, hi + 1):
                    t = relocs.get(j * 4)
                    s = dol.string(t[1]) if isinstance(t, tuple) else (_str_at(b, t) if t is not None else None)
                    if s:
                        own.add(s)
            else:
                own = _dol_strings(d, lo, hi)
            if any(WII_LIB.search(s) for s in own):
                continue
            ok = any(s in gamenames or s in secrets for s in own)
            for j in range(i + 1, min(len(w), i + 10)):
                if ok or not (w[j] >> 26 == 18 and w[j] & 3 == 1):
                    continue
                t = relocs.get(j * 4) if is_rel else None
                tgt = (t[1] if isinstance(t, tuple) else None) if is_rel else _bl_target(d, j)
                ok = bool(tgt) and any(WII_LIB.search(s) for s in _callee_strings(dol, tgt, 3, set()))
                break
            if ok:
                out[v] += 1
    return [v for v, _ in out.most_common()]


def gameid_hints(files, gamenames, secrets, taken, sake=()):
    return (
        ds_gameid_hints(files, gamenames, secrets, taken, sake)
        if "arm9.bin" in files
        else wii_gameid_hints(files, gamenames, secrets, taken)
    )


def doc_tables(text):
    """{gamename: tables} from the Sake documentation's "NNNN / gamename" sections and "# table, ..." lines."""
    out, cur = collections.defaultdict(set), None
    for line in text[text.find("Tables:") :].splitlines():
        if m := re.match(r"^(?:\d{4}|\?{4}) / (\S+)\s*$", line):
            cur = m.group(1).lower()
        elif cur and (m := re.match(r"^# (.+)$", line)):
            out[cur] |= {t.split(" (")[0].strip(" ?") for t in m.group(1).split(",")} - {""}
    return out


def units(root, ckey):
    """(unit, all code concatenated, {file name: data}) per game folder (disc, DS, or unpacked WAD)."""
    for d, dirs, files in os.walk(root):
        dirs[:] = [x for x in dirs if not x.startswith(".")]
        code = sorted(f for f in files if f.lower().endswith((".bin", ".dol", ".rel", ".rso", ".sel", ".elf", ".app")))
        parts = {}
        for f in code:
            b = open(os.path.join(d, f), "rb").read()
            if f.endswith(".app"):  # unpacked WAD: keep code contents only, the DOL under the name the Wii scan expects
                if not is_code(b):
                    continue
                if is_dol(b) and "main.dol" not in parts:
                    f = "main.dol"
            parts[f] = b
        if parts:
            yield os.path.relpath(d, root), b"\0".join(parts.values()), parts
        for f in sorted(files):
            if f.endswith(".wad") and ckey:  # WADs saved whole by older wfc_dump runs
                try:
                    parts = [unwrap(c) for _, _, c in wad_contents(open(os.path.join(d, f), "rb").read(), ckey)]
                except Exception as e:
                    print(f"{f}: WAD error {e!r}", file=sys.stderr)
                    continue
                dol = next((c for c in parts if is_dol(c)), None)
                yield os.path.join(os.path.relpath(d, root), f), b"\0".join(parts), {"main.dol": dol} if dol else {}


def known_tables(repo):
    """gamename -> set of table ids yawfc already defines ("game/table" keys in sake/*.go)."""
    out = collections.defaultdict(set)
    for f in glob.glob(os.path.join(repo, "sake", "*.go")):
        for g, t in re.findall(r'"([A-Za-z0-9]+)/([A-Za-z0-9_]+)"', open(f, encoding="utf-8").read()):
            out[g.lower()].add(t)
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("bins", help="wfc_bins folder made by wfc_dump.py")
    ap.add_argument("--tsv", default=os.path.join(os.path.dirname(__file__), "..", "game_list.tsv"))
    ap.add_argument("--common-key", help="16-byte Wii common key (needed for .wad)")
    ap.add_argument("--korean-key", help="16-byte Wii Korean common key (Korean .wad)")
    ap.add_argument("--sake-doc", help="Sake documentation text; its per-game tables count as known")
    ap.add_argument("-o", "--out", default="keyscan.tsv")
    a = ap.parse_args()
    ckey = [open(k, "rb").read(16) if k else None for k in (a.common_key, a.korean_key)] if a.common_key else None
    rows = [r for r in csv.reader(open(a.tsv, encoding="utf-8"), delimiter="\t") if len(r) > 1][
        1:
    ]  # skip header and comment lines
    games = {r[1]: r for r in rows if len(r[1]) >= 4}
    known_gs = {r[5][:20] for r in rows if r[5]}
    all_ids = {int(r[2]) for r in rows if r[2]}
    tables = known_tables(os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
    if a.sake_doc:
        for g, t in doc_tables(open(a.sake_doc, encoding="utf-8").read()).items():
            tables[g] |= t

    secrets = {r[3] for r in rows if r[3]}
    report = []
    chk = {"secret": [0, 0], "gskey": [0, 0], "table": [0, 0], "gameid": [0, 0], "gamename+secret pair": [0, 0]}
    net = []
    for unit, blob, files in units(a.bins, ckey):
        n = net_info(blob)
        if n["wfc"] or n["gamestats"] or n["letterform"] or n["dls1"] or n["hosts"]:
            net.append(
                [
                    unit,
                    n["wfc"],
                    n["gamestats"],
                    n["letterform"],
                    n["dls1"],
                    ",".join(n["dls1_login"]),
                    ",".join(n["hosts"]),
                ]
            )
        r = scan(blob, games)
        if not (r["names"] or r["wfc"] or r["gs"]):
            continue
        new_gs = {k: n for k, n in r["gs"].items() if k not in known_gs}
        loose = sorted(r["gs_loose"] - known_gs)
        sake = ",".join(r["sake_names"])
        # gamename + secret pairs found without game_list.tsv
        for g, t in sorted(r["pairs"]):
            if g in games:
                if games[g][3]:
                    continue
                r["names"].setdefault(g, set()).add(t)  # known gamename without a secret: NEW_SECRET below
                continue
            hints = gameid_hints(files, set(games) | {g}, secrets | {t}, all_ids, r["sake_names"]) if r["sake"] else []
            report.append(
                [
                    unit,
                    g,
                    "",
                    r["sake"],
                    r["gamestats"],
                    "",
                    t,
                    "",
                    ",".join(k for k, n in new_gs.items() if n == g),
                    "",
                    "",
                    hints,
                    sake,
                    "NEW_GAMENAME",
                ]
            )
        if not r["names"]:
            if any(g not in games for g, _ in r["pairs"]) and not new_gs:
                continue  # already reported as NEW_GAMENAME
            status = "UNKNOWN_GAMENAME" + (" NEW_GSKEY" if new_gs else "")
            hints = gameid_hints(files, games, secrets, all_ids, r["sake_names"]) if r["sake"] else []
            report.append(
                [
                    unit,
                    ",".join(sorted(set(new_gs.values()) - {""})),
                    "",
                    r["sake"],
                    r["gamestats"],
                    "",
                    "",
                    "",
                    ",".join(sorted(new_gs)),
                    ",".join(loose),
                    "",
                    hints,
                    sake,
                    status,
                ]
            )
            continue
        for name, cands in sorted(r["names"].items()):
            row = games[name]
            secret, gskey = row[3], row[5][:20]
            gid = int(row[2]) if row[2] else None
            status = []
            if secret:
                chk["secret"][1] += 1
                chk["secret"][0] += secret in cands
                if r["wfc"]:
                    chk["gamename+secret pair"][1] += 1
                    chk["gamename+secret pair"][0] += (name, secret) in r["pairs"]
            elif cands:
                status.append("NEW_SECRET")
            if gskey:
                chk["gskey"][1] += 1
                chk["gskey"][0] += gskey in r["gs"] or gskey in r["gs_loose"]
            mine = [k for k, n in new_gs.items() if n in ("", name)]
            if not gskey and mine:
                status.append("NEW_GSKEY")
            ids = gameid_hints(files, games, secrets, all_ids - {gid}, r["sake_names"]) if r["sake"] else []
            found = {t.lower() for t in r["sake_names"]}
            for t in tables.get(name.lower(), ()):
                chk["table"][1] += 1
                chk["table"][0] += t.lower() in found
            if r["sake_names"] and name.lower() not in tables and r["sake"]:
                status.append("NEW_TABLES")
            report.append(
                [
                    unit,
                    name,
                    row[0],
                    r["sake"],
                    r["gamestats"],
                    secret,
                    ",".join(sorted(cands)),
                    gskey,
                    ",".join(mine),
                    ",".join(loose) if not gskey else "",
                    row[2],
                    ids,
                    sake,
                    " ".join(status),
                ]
            )

    # a value hinted in 3+ different games is an SDK constant next to the same Gdb strings, not an ID
    seen = collections.defaultdict(set)
    for r in report:
        for v in r[11]:
            seen[v].add(r[1] or r[0])
    for r in report:
        r[11] = [v for v in r[11] if len(seen[v]) < 3]
        if r[10]:
            chk["gameid"][1] += r[3] is True
            chk["gameid"][0] += r[3] is True and int(r[10]) in r[11]
        elif r[1] and not r[10] and r[11]:
            r[-1] = (r[-1] + " NEW_GAMEID").strip()
        r[11] = ",".join(map(str, r[11]))

    with open(a.out, "w", newline="") as o:
        w = csv.writer(o, delimiter="\t")
        w.writerow(
            [
                "unit",
                "gamename",
                "title",
                "sake_url",
                "gamestats",
                "tsv_secret",
                "secret_candidates",
                "tsv_gskey",
                "gskey_candidates",
                "gskey_loose",
                "tsv_gameid",
                "gameid_hints",
                "sake_names",
                "status",
            ]
        )
        w.writerows(report)
    net_out = os.path.splitext(a.out)[0] + ".net.tsv"
    with open(net_out, "w", newline="") as o:
        w = csv.writer(o, delimiter="\t")
        w.writerow(["unit", "wfc", "gamestats", "letterform", "dls1", "dls1_login", "other_hosts"])
        w.writerows(net)
    print(
        f"{len(net)} games with network code -> {net_out} "
        f"({sum(not r[1] and bool(r[6]) for r in net)} with other servers but no WFC host, "
        f"{sum(r[2] == 'tcp+http' for r in net)} gamestats over both TCP and HTTP, "
        f"{sum(r[3] for r in net)} letterform, {sum(r[4] for r in net)} DLS1)",
        file=sys.stderr,
    )
    new = [r for r in report if "NEW" in r[-1] or "UNKNOWN" in r[-1]]
    for r in new:
        print("\t".join(map(str, [r[-1], r[1], r[0], r[6], r[8], r[11], r[12][:120]])))
    print(f"\n{len(report)} WFC hits, {len(new)} with new/unknown keys -> {a.out}", file=sys.stderr)
    for k, (hit, n) in chk.items():
        if n:
            print(f"self-check: {hit}/{n} known {k}s rediscovered", file=sys.stderr)


if __name__ == "__main__":
    main()
