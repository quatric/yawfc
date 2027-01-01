#!/usr/bin/env python3
"""Builds the Wii Music site's data from an extracted US disc.

    build_data.py DISC SOUNDS MESSAGES ART OUT [--catalog FILE]

DISC      extracted disc (sys/main.dol, files/)
SOUNDS    the sound archive unpacked with `wbrsar extract`: *.brseq, *.brbnk,
          *.brwar and sounds.tsv
MESSAGES  the English message archive decoded to text
ART       folder with the cover backgrounds and frames as PNG, plus AppMii/
OUT       gets songs, instruments, drum patterns and cover art

The output comes from the game, so it stays out of the repository and sits
beside the server as wiimusic-data/. Only the catalog (names and numbers) is
checked in. Needs Pillow.
"""

import argparse, json, re, struct
from pathlib import Path

SONGS, SONG_SIZE, SONG_AT = 50, 0xBC, 0x805A0428
CFG_AT, CFG_SIZE = 0x80596188, 0xA0
# Sequence name of each pitched instrument, in the game's own order.
MELODIC = """PIANO MARIMBA VIBLAPHONE STEELPAN DULCIMER HANDBELL CEMBALO TIMPANI GINGA_PIANO TOY_PIANO
DOG CAT RAPPER FOLK_GUITAR ELECTRIC_GUITAR ELECTRIC_BASS WOOD_BASS UKULELE BANJO SITAR SHAMISEN HARP
GINGA_GUITAR GINGA_BASS JEWS_HARP VIOLIN CELLO TRUMPET SAX FLUTE CLARINET TUBA ACCORDION HARMONICA
BAGPIPE RECORDER GINGA_HORN NINTENDO VOCAL_FEMALE VOCAL_MALE""".split()
DRUMS = """DRUMS ROCK_DRUMS JAZZ_DRUMS LATIN_DRUMS SLOW_BEAT_DRUMS CONGA MARACAS TAMBOURINE CUICA COWBELL
HANDCLAP BELL CASTANET GUIRO TIMBALES DJEMBE JAPANESE_DRUM CHEERLEADER SNARE_DRUM BASS_DRUM GINGA_DRUM
GINGA_CONGA DJ MARTIAL_ARTIST REGGEE_DRUMS WHISTLE HUMAN_BEAT_BOX NORMAL_REAL_DRUMS ROCK_REAL_DRUMS
JAZZ_REAL_DRUMS GINGA_REAL_DRUMS""".split()
SUSTAINED = set(range(25, 40))
VOICES = {38: (37, 101, 102), 39: (103, 104, 105)}  # the three vowels of each singer
STAGES = [
    (0, "Concert Hall", 8),
    (2, "Electro Stage", 1),
    (3, "Harmony High-Rise", 5),
    (4, "Live Club", 3),
    (5, "Music Mountain", 2),
    (6, "Beachside Drive", 4),
    (7, "Galactic Voyage", 7),
    (8, "Sweet Stage", 6),
    (9, "Park Square", 9),
    (10, "Music Room", 10),
]
# The percussion each song has in its own style; the game sets these up as it starts.
# fmt: off
PERCUSSION = [
    (43, 46), (-1, -1), (58, 52), (59, 46), (40, 50), (58, 52), (-1, -1), (-1, -1), (42, 45), (41, 47),
    (42, 46), (59, 58), (56, 51), (49, 46), (58, 52), (40, 47), (43, 46), (64, -1), (59, 47), (-1, -1),
    (51, 52), (46, 45), (62, 50), (59, 58), (51, -1), (62, 50), (42, 53), (50, 47), (58, 52), (48, 54),
    (53, 47), (56, 51), (64, -1), (42, 45), (40, 47), (58, 46), (40, 50), (46, 45), (60, 47), (40, 47),
    (44, 50), (42, 45), (42, 45), (40, 49), (40, 46), (-1, -1), (58, 59), (60, 47), (46, 45), (41, 47),
]
# fmt: on
TUTES = ["Susie", "J.J.", "Pedro", "Bob", "Peter", "Natalie"]


class Dol:
    def __init__(self, path):
        self.d = path.read_bytes()
        h = struct.unpack(">54I", self.d[:216])
        self.parts = [(h[18 + i], h[i], h[36 + i]) for i in range(18) if h[36 + i]]

    def read(self, addr, n):
        for va, off, size in self.parts:
            if va <= addr < va + size:
                return self.d[off + addr - va : off + addr - va + n]
        raise ValueError(hex(addr))

    def get(self, fmt, addr):
        v = struct.unpack(">" + fmt, self.read(addr, struct.calcsize(">" + fmt)))
        return v[0] if len(v) == 1 else v


class Seq:
    """Just enough of the sequence format to list the notes it plays."""

    def __init__(self, path):
        d = path.read_bytes()
        off, size = struct.unpack(">II", d[0x10:0x18])
        self.d = d[off + struct.unpack(">I", d[off + 8 : off + 12])[0] : off + size]

    def run(self, start=0, limit=20000, program=None):
        d, out = self.d, []

        def varlen(p):
            v = 0
            while True:
                b = d[p]
                p += 1
                v = v << 7 | b & 127
                if b < 128:
                    return v, p

        def track(tr, p, t, prog, depth):
            wait, shift, stack, regs = True, 0, [], {}
            for _ in range(limit):
                at, c = p, d[p]
                p += 1
                by_var = False
                if c == 0xA2:  # runs only when looping freely: step over it
                    q = d[p]
                    p += 1
                    if start == 0:
                        p += 3 if q in (0x89, 0x8A) else 4 if q in (0x88, 0xF0) else 1
                        continue
                    c = q
                if c in (0xA0, 0xA1):
                    by_var, c, p = c, d[p], p + 1

                def arg(p, kind):
                    if by_var == 0xA1:
                        return None, p + 1
                    if by_var == 0xA0:
                        return None, p + 4
                    if kind == "v":
                        return varlen(p)
                    return (d[p], p + 1) if kind == 1 else (struct.unpack(">h", d[p : p + 2])[0], p + 2)

                if c < 128:
                    vel = d[p]
                    n, p = arg(p + 1, "v")
                    out.append((tr, t, c + shift, vel, n, prog, dict(regs)))
                    if wait:
                        if not n and start:
                            return
                        t += n or 0
                elif c == 0x80:
                    n, p = arg(p, "v")
                    t += n or 0
                elif c == 0x81:
                    prog, p = arg(p, "v")
                elif c == 0x88:
                    if depth < 4:
                        track(d[p], int.from_bytes(d[p + 1 : p + 4], "big"), t, prog, depth + 1)
                    p += 4
                elif c == 0x89:
                    q = int.from_bytes(d[p : p + 3], "big")
                    p += 3
                    if q <= at and not start:
                        return
                    p = q
                elif c == 0x8A:
                    stack.append(p + 3)
                    p = int.from_bytes(d[p : p + 3], "big")
                elif c == 0xFD:
                    if not stack:
                        return
                    p = stack.pop()
                elif c == 0xFF:
                    return
                elif c == 0xFE:
                    p += 2
                elif c == 0xF0:
                    p += 3 if d[p] >= 0xE0 else 4
                elif c == 0xC7:
                    wait, p = arg(p, 1)
                elif c == 0xC3:
                    v, p = arg(p, 1)
                    shift = 0 if v is None else v - 256 if v > 127 else v
                elif 0xB0 <= c <= 0xDF:
                    regs[c], p = arg(p, 1)
                elif 0xE0 <= c <= 0xEF:
                    regs[c], p = arg(p, 2)
                else:
                    return

        track(0, start, 0, program, 0)
        return out


class Bank:
    def __init__(self, bank, waves):
        self.b, self.w = bank.read_bytes(), waves.read_bytes()

    def regions(self, prog):
        b, base, out = self.b, 0x28, []

        def ref(p, rng, depth):
            walk(b[p + 1], struct.unpack(">I", b[p + 4 : p + 8])[0], rng, depth)

        def walk(kind, off, rng, depth):
            a = base + off

            def cut(lo, hi):
                return (lo, hi, rng[2], rng[3]) if depth == 0 else (rng[0], rng[1], lo, hi)

            if kind == 1:
                out.append((rng, a))
            elif kind == 2:
                n, lo, q = b[a], 0, a + (1 + b[a] + 3 & ~3)
                for i in range(n):
                    ref(q + 8 * i, cut(lo, b[a + 1 + i]), depth + 1)
                    lo = b[a + 1 + i] + 1
            elif kind == 3:
                for i in range(b[a + 1] - b[a] + 1):
                    ref(a + 4 + 8 * i, cut(b[a] + i, b[a] + i), depth + 1)

        ref(base + 4 + 8 * prog, (0, 127, 0, 127), 0)
        return [
            dict(
                lo=r[0],
                hi=r[1],
                vlo=r[2],
                vhi=r[3],
                wave=struct.unpack(">i", b[a : a + 4])[0],
                adsr=list(b[a + 4 : a + 8]),
                key=b[a + 12],
                vol=b[a + 13],
                pan=b[a + 14],
                tune=struct.unpack(">f", b[a + 16 : a + 20])[0],
            )
            for r, a in out
        ]

    def wave(self, n):
        w, table, data = self.w, struct.unpack(">I", self.w[0x10:0x14])[0], struct.unpack(">I", self.w[0x18:0x1C])[0]
        off, size = struct.unpack(">II", w[table + 16 + 12 * n : table + 24 + 12 * n])
        r = w[data + off : data + off + size]
        assert r[:4] == b"RWAV", n
        q, snd = struct.unpack(">I", r[0x10:0x14])[0] + 8, struct.unpack(">I", r[0x18:0x1C])[0] + 8
        assert r[q] == 2, "expected ADPCM"
        start, end, chans, at = struct.unpack(">4I", r[q + 8 : q + 24])
        ch = q + struct.unpack(">I", r[q + chans : q + chans + 4])[0]
        first, coef = struct.unpack(">II", r[ch : ch + 8])
        count = lambda x: x // 16 * 14 + max(0, x % 16 - 2)
        n = count(end) + 1
        # The data offset in the header counts from the start of the sound block.
        return dict(
            rate=struct.unpack(">H", r[q + 4 : q + 6])[0],
            loop=r[q + 1],
            start=count(start),
            count=n,
            coef=struct.unpack(">16h", r[q + coef : q + coef + 32]),
            data=r[snd + first : snd + first + (n + 13) // 14 * 8],
        )


def messages(path):
    out, last = {}, None
    for line in path.read_text("utf-8").splitlines():
        if m := re.match(r"\s*([0-9a-f]+)\s+@\w+ \[[^\]]*\] = (.*)", line):
            last = int(m[1], 16)
            out[last] = m[2]
        elif last is not None and (m := re.match(r"\s*\+ (.*)", line)):
            out[last] += m[1]
    return {k: re.sub(r"\\n", " ", v).strip() for k, v in out.items()}


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    for a in ("disc", "sounds", "messages", "art", "out"):
        ap.add_argument(a, type=Path)
    ap.add_argument("--catalog", type=Path, default=Path(__file__).parent.parent / "catalog.json")
    o = ap.parse_args()
    dol, msg, snd = Dol(o.disc / "sys/main.dol"), messages(o.messages), o.sounds
    rows = [l.split("\t") for l in (snd / "sounds.tsv").read_text().splitlines()]
    sounds = {r[0]: r for r in rows if len(r) >= 4}
    order = [r[1] for r in rows if re.fullmatch(r"RP_SSN_\w+_SONG", r[0])]
    for d in ("songs", "instruments", "covers"):
        (o.out / d).mkdir(parents=True, exist_ok=True)

    songs = []
    for i in range(SONGS):
        a = SONG_AT + i * SONG_SIZE
        label = dol.read(dol.get("I", a + 0x10), 40).split(b"\0")[0].decode()
        beats, bpm, intro = dol.get("3I", a + 0x1C)
        ts = dol.get("B", a + 0x18)
        notes = [n for n in Seq(snd / f"{order[i]}.brseq").run() if n[0] in (0, 1, 2, 3, 4, 5, 14, 15)]
        notes.sort(key=lambda n: n[1])
        b = b"WMSC" + struct.pack("<3i", ts, intro, len(notes))
        b += b"".join(struct.pack("<4i", n[0], n[1], n[2], n[4] or 0) for n in notes)
        # The Tutes' own score: the song's end, then track, tick, key, velocity and length of each cue.
        cues = [n for n in Seq(snd / f"{order[i].removesuffix('_SONG')}_SCORE.brseq").run() if n[0] < 8]
        cues.sort(key=lambda n: n[1])
        b += b"WMST" + struct.pack("<4i", beats * 48, len(cues), *PERCUSSION[i])
        b += b"".join(struct.pack("<5i", n[0], n[1], n[2], n[3], n[4] or 0) for n in cues)
        (o.out / f"songs/{i}.bin").write_bytes(b)
        songs.append(
            dict(
                id=i,
                title=msg[0xC800 + i * 256],
                label=label,
                beatsPerBar=ts,
                beats=beats,
                bpm=bpm,
                intro=intro,
                tempo=[round(x, 4) for x in dol.get("5f", a + 0x2C)],
            )
        )

    bank, insts = Bank(snd / "RP_SSN_BANK.brbnk", snd / "RP_SSN_BANK.brwar"), []
    for i, name in enumerate(MELODIC + DRUMS):
        a = CFG_AT + i * CFG_SIZE
        regions, extra = [], {}
        if i < 40:
            first = Seq(snd / f"{sounds['RP_SSN_INST_' + name][1]}.brseq").run(
                int(sounds["RP_SSN_INST_" + name][2]), 40
            )[0]
            regs = first[6]
            if regs.get(0xCA):
                extra["vibrato"] = [
                    regs[0xCA] / 128,
                    regs.get(0xCB, 16) * 0.390625,
                    regs.get(0xE0, 0) * 5 / 1000,
                    regs.get(0xCC, 0),
                ]
            for v, prog in enumerate(VOICES.get(i, (first[5],))):
                for r in bank.regions(prog):
                    if regs.get(0xD0):
                        r["adsr"][0] = regs[0xD0]
                    regions.append(dict(r, sound=v))
        else:
            for n in range(10 if i >= 67 else 7):
                s = sounds.get(f"RP_SSN_PERC_{name}_{n + 1}")
                if not s:
                    continue
                for h in Seq(snd / f"{s[1]}.brseq").run(int(s[2]), 40):
                    if h[1] > 96:
                        continue
                    for r in bank.regions(h[5] or 0):
                        if r["lo"] <= h[2] <= r["hi"] and r["vlo"] <= h[3] <= r["vhi"]:
                            vol = h[6].get(0xC1)
                            regions.append(
                                dict(
                                    r,
                                    sound=n,
                                    play=h[2],
                                    delay=h[1],
                                    vol=round(r["vol"] * (h[3] / 127) ** 1 * ((vol if vol is not None else 127) / 127)),
                                    pan=max(0, min(127, r["pan"] + (h[6].get(0xC0) or 64) - 64)),
                                )
                            )
        seen, waves, blob = {}, [], b""
        for r in regions:
            w = r["wave"]
            if w not in seen:
                v = bank.wave(w)
                seen[w] = len(waves)
                waves.append(
                    dict(
                        rate=v["rate"],
                        loop=v["loop"],
                        start=v["start"],
                        count=v["count"],
                        coef=v["coef"],
                        at=len(blob),
                        size=len(v["data"]),
                    )
                )
                blob += v["data"]
            r["wave"] = seen[w]
            r["tune"] = round(r["tune"], 5)
        # One file each: header length, header, then the sounds.
        head = json.dumps(dict(regions=regions, waves=waves, **extra), separators=(",", ":")).encode()
        head += b" " * (-len(head) % 4)
        (o.out / f"instruments/{i}.bin").write_bytes(struct.pack("<I", len(head)) + head + blob)
        name_id = dol.get("I", a + 0x18)
        insts.append(
            dict(
                id=i,
                name=msg[name_id << 8],
                curve=[round(x, 4) for x in dol.get("6f", a + 0x44)],
                hi=dol.get("h", a + 0x6A),
                lo=dol.get("h", a + 0x6C),
                shift=list(dol.get("4h", a + 0x6E)),
                poly=dol.get("I", a + 0x78),
                pattern=i - 40 if 40 <= i < 67 else -1,
                sustained=int(i in SUSTAINED),
            )
        )
    (o.out / "patterns.bin").write_bytes(
        (o.disc / "ADData.exbin").read_bytes()
        if (o.disc / "ADData.exbin").exists()
        else (o.art / "ADData.exbin").read_bytes()
        + next(f for f in (o.disc / "ADPattern.exbin", o.art / "ADPattern.exbin") if f.exists()).read_bytes()
    )

    from PIL import Image

    for f in sorted(o.art.glob("*mi_jacket*.png")):
        m = re.search(r"mi_jacket(Bg_template|Bg_stage|Frame)_(\d\d)", f.name)
        kind = {"Bg_template": "template", "Bg_stage": "stage", "Frame": "frame"}[m[1]]
        Image.open(f).save(o.out / f"covers/{kind}-{int(m[2])}.png", optimize=True)
    tutes = [dict(name=n + " Tute") for n in TUTES]
    bands = {str(k): msg[0x5DC00 + k * 256].replace(r"\z{600,0}", "%s") for k in range(33)}
    cat = dict(
        songs=songs,
        instruments=insts,
        tutes=tutes,
        bands=bands,
        stages=[dict(id=a, name=b, art=c) for a, b, c in STAGES],
    )
    o.catalog.write_text(json.dumps(cat, ensure_ascii=False, indent=1) + "\n", "utf-8")
    print(len(songs), "songs,", len(insts), "instruments")


if __name__ == "__main__":
    main()
