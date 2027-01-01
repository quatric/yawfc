#!/usr/bin/env python3
"""Builds models.json.gz, what the site needs to draw album covers the way the game does.

usage: build_models.py <extracted game files> <main.dol> <output folder>

The game files are its archives unpacked with Wiimms SZS Tools (Common_MusicKokeshi_common and so on). The output has the
Mii bodies, the Tutes, the instruments, the outfits, every material's TEV setup, and each instrument's five cover poses.
Needs wimgt and Pillow.
"""

import base64, gzip, json, math, struct, subprocess, sys, tempfile
from pathlib import Path
from PIL import Image
import io

G, DOL, OUT = Path(sys.argv[1]), Path(sys.argv[2]).read_bytes(), Path(sys.argv[3])
KOKESHI, STATIC, ANIMS = (G / f"Common_Music{n}_common" for n in ("Kokeshi", "Static", "ShdSsnAnim"))

u32 = lambda d, o: struct.unpack_from(">I", d, o)[0]
s32 = lambda d, o: struct.unpack_from(">i", d, o)[0]
u16 = lambda d, o: struct.unpack_from(">H", d, o)[0]
s16 = lambda d, o: struct.unpack_from(">h", d, o)[0]
fl = lambda d, o, n: list(struct.unpack_from(f">{n}f", d, o))

# ---- main.dol ----
_h = struct.unpack(">54I", DOL[:216])
SECTIONS = [(_h[18 + i], _h[i], _h[36 + i]) for i in range(18) if _h[36 + i]]


def at(a, n):
    for va, o, s in SECTIONS:
        if va <= a < va + s:
            return DOL[o + a - va : o + a - va + n]
    return b""


def text(a):
    return at(a, 64).split(b"\0")[0].decode("latin1")


# Each part of an instrument: archive, model, offset, joint, flags (0x8059BCD8, 32 bytes a row).
PARTS = []
for i in range(118):
    r = at(0x8059BCD8 + 32 * i, 32)
    PARTS.append((text(u32(r, 0)).split("/")[-1], text(u32(r, 4)), fl(r, 8, 3), u16(r, 20)))
# The favourite colours the outfits use (0x80516FF0), and the animation set of each instrument (0x805A60A8).
COLOURS = [list(at(0x80516FF0 + 4 * i, 4)) for i in range(12)]
SUITS = [list(at(0x80508CB8 + 4 * i, 4)) for i in range(12)]  # the animal costumes have their own shades
SETS = [text(u32(at(0x805A60A8 + 4 * i, 4), 0)) for i in range(67)]

# Which rows of PARTS each instrument uses.
DRUMS = [61, 64, 65]
ROWS = {
    0: [0],
    1: [1, 2, 3],
    2: [4, 5, 6],
    3: [7, 8, 9],
    4: [10, 11, 12],
    5: [13, 14],
    6: [15],
    7: [16, 17, 18],
    8: [19],
    9: [20],
    10: [21, 22],
    11: [23, 24],
    12: [27, 28],
    **{i: [i + 16] for i in range(13, 20)},
    20: [36, 37],
    21: [25, 26],
    22: [38],
    23: [39],
    24: [40],
    25: [41, 42],
    26: [43, 44, 45],
    **{i: [i + 19] for i in range(27, 38)},
    38: [57],
    39: [57],
    40: DRUMS,
    41: DRUMS,
    42: [61, 66, 67],
    43: DRUMS,
    44: DRUMS,
    45: [60],
    46: [58, 59],
    47: [74],
    48: [105, 106],
    49: [111, 112],
    50: [101, 102],
    51: [83, 84, 85],
    52: [81, 82],
    53: [107, 108],
    54: [71, 72, 73],
    55: [91, 92, 93],
    56: [94, 95, 96],
    57: [99, 100],
    58: [75, 76, 77],
    59: [78, 79, 80],
    60: [70, 64, 65],
    61: [88],
    62: [89],
    63: [97, 98],
    64: DRUMS,
    65: [113],
    66: [116],
}
# Where the game's own name for an animation set isn't its file's. Anything a set lacks is borrowed from its relatives.
FILES = {
    "HandCrap": "Handclap",
    "BassDrums": "BassDrum",
    "Jazzdrums": "JazzDrums",
    "ReggaeDrums": "ReggeeDrums",
}
RELATIVES = {
    "Cembalo": "Piano",
    "ToyPiano": "Piano",
    "GingaPiano": "Piano",
    "GingaGuitar": "ElectricGuitar",
    "GingaBass": "ElectricBass",
    **{n: "Drums" for n in ("RockDrums", "JazzDrums", "ReggeeDrums", "GingaDrums", "LatinDrums", "SlowBeatDrums")},
}
# Performers who wear their own outfit; everybody else gets the band's suit.
OUTFITS = {10: "Wear05", 11: "Wear02", 12: "Wear06", 57: "Wear07", 62: "Wear04", 63: "Wear03", 66: "Wear08"}
HEADS = {10: ("Obj_Dog.brres", "Head_Dog"), 11: ("Obj_Cat.brres", "head_cat")}


# ---- archives ----
class Brres:
    def __init__(self, path):
        self.path = Path(path)
        d = self.d = self.path.read_bytes()
        self.dir = {n: dict(self.group(o)) for n, o in self.group(u16(d, 12) + 8)}

    def name(self, o):
        return self.d[o : o + u32(self.d, o - 4)].decode("shift-jis", "replace")

    def group(self, g):
        d = self.d
        return [
            (self.name(g + u32(d, g + 16 + 16 * i)), g + u32(d, g + 20 + 16 * i)) for i in range(1, u32(d, g + 4) + 1)
        ]


def mul(a, b):
    return [[sum(a[i][k] * b[k][j] for k in range(3)) + (a[i][3] if j == 3 else 0) for j in range(4)] for i in range(3)]


def srt(s, r, t):
    x, y, z = (math.radians(v) for v in r)
    cx, sx, cy, sy, cz, sz = math.cos(x), math.sin(x), math.cos(y), math.sin(y), math.cos(z), math.sin(z)
    m = [
        [cy * cz, sx * sy * cz - cx * sz, cx * sy * cz + sx * sz],
        [cy * sz, sx * sy * sz + cx * cz, cx * sy * sz - sx * cz],
        [-sy, sx * cy, cx * cy],
    ]
    return [[m[i][j] * s[j] for j in range(3)] + [t[i]] for i in range(3)]


class Model:
    SECTIONS = "defs bones pos nrm clr uv furv furp mat shd obj tex pltt user".split()

    def __init__(self, br, name):
        self.br, self.name = br, name
        d, m = br.d, br.dir["3DModels(NW4R)"][name]
        self.d, self.m = d, m
        assert u32(d, m + 8) == 11
        self.sec = {
            k: dict(br.group(m + u32(d, m + 16 + 4 * i))) if u32(d, m + 16 + 4 * i) else {}
            for i, k in enumerate(self.SECTIONS)
        }
        self.bones = []
        for n, o in self.sec["bones"].items():
            p = s32(d, o + 0x5C)
            self.bones.append(
                {
                    "name": n,
                    "index": u32(d, o + 12),
                    "node": u32(d, o + 16),
                    "parent": u32(d, o + p + 12) if p else -1,
                    "srt": (fl(d, o + 32, 3), fl(d, o + 44, 3), fl(d, o + 56, 3)),
                }
            )
        self.bones.sort(key=lambda b: b["index"])
        self.bone_of = {b["node"]: b["index"] for b in self.bones}

    def world(self, anim=None, frame=0.0, root=None):
        """Every bone's matrix, in the model's own space. The cover holds carried instruments' players at a fixed root."""
        out = []
        for b in self.bones:
            v = anim.srt(b["name"], frame, b["srt"]) if anim else None
            s, r, t = v or b["srt"]
            local = srt(s, r, root if root and b["parent"] < 0 else t)
            out.append(mul(out[b["parent"]], local) if b["parent"] >= 0 else local)
        return out

    def array(self, kind, index):
        d = self.d
        for o in self.sec[kind].values():
            if u32(d, o + 16) != index:
                continue
            p, comp, form = o + s32(d, o + 8), u32(d, o + 20), u32(d, o + 24)
            if kind == "clr":
                stride, n = d[o + 28], u16(d, o + 30)
                out = []
                for i in range(n):
                    q = p + stride * i
                    if form == 0:
                        v = u16(d, q)
                        c = [(v >> 11) * 255 // 31, (v >> 5 & 63) * 255 // 63, (v & 31) * 255 // 31, 255]
                    elif form in (1, 2):
                        c = [*d[q : q + 3], 255]
                    elif form == 3:
                        v = u16(d, q)
                        c = [(v >> s & 15) * 17 for s in (12, 8, 4, 0)]
                    elif form == 4:
                        v = int.from_bytes(d[q : q + 3], "big")
                        c = [(v >> s & 63) * 255 // 63 for s in (18, 12, 6, 0)]
                    else:
                        c = list(d[q : q + 4])
                    out.append(c)
                return out
            div, stride, n = d[o + 28], d[o + 29], u16(d, o + 30)
            size = {"pos": 2 + comp, "nrm": 3, "uv": 1 + comp}[kind]
            read, width = [
                (lambda a: d[a], 1),
                (lambda a: struct.unpack_from("b", d, a)[0], 1),
                (lambda a: u16(d, a), 2),
                (lambda a: s16(d, a), 2),
                (lambda a: fl(d, a, 1)[0], 4),
            ][form]
            k = 1.0 if form == 4 else 1 / (1 << div)
            return [[read(p + stride * i + width * j) * k for j in range(size)] for i in range(n)]
        return []

    def export(self):
        """Triangles per material: bone (0xFFFF where several share a point, which then sits in the model's own space), position, normal, colour, and up to two texture coordinates for every corner."""
        d, groups, order = self.d, {}, []
        mats, objs = list(self.sec["mat"].values()), list(self.sec["obj"].values())
        # The draw lists pair shapes with materials.
        table = self.m + 16 + 4 * len(self.SECTIONS) + 4
        mtx = table + u32(d, table + 0x24) if u32(d, table + 0x24) < 0x10000 else None
        ids = [s32(d, mtx + 4 + 4 * i) for i in range(u32(d, mtx))] if mtx else []
        for key in ("DrawOpa", "DrawXlu"):
            p = self.sec["defs"].get(key)
            while p and d[p] != 1:
                if d[p] == 4:
                    order.append((u16(d, p + 1), u16(d, p + 3), key == "DrawXlu"))
                    p += 8
                elif d[p] == 0:
                    p += 1
                else:
                    raise ValueError("unknown draw command")
        out = []
        for mi, oi, xlu in order:
            mo, oo = [o for o in mats if u32(d, o + 12) == mi][0], [o for o in objs if u32(d, o + 0x3C) == oi][0]
            lo, hi, vat = 0, 0, [0, 0, 0]
            p = oo + 0x18 + u32(d, oo + 0x20)
            end = p + u32(d, oo + 0x1C)
            while p < end:
                if d[p] == 8:
                    r, v = d[p + 1], u32(d, p + 2)
                    p += 6
                    if r == 0x50:
                        lo = v
                    elif r == 0x60:
                        hi = v
                    elif r >= 0x70:
                        vat[(r >> 4) - 7] = v
                elif d[p] == 0x10:
                    p += 5 + 4 * (u16(d, p + 1) + 1)
                else:
                    p += 1
            single = s32(d, oo + 8)
            arr = {
                "pos": self.array("pos", s16(d, oo + 0x48)),
                "nrm": self.array("nrm", s16(d, oo + 0x4A)),
                "clr": self.array("clr", s16(d, oo + 0x4C)),
            }
            uvs = [self.array("uv", s16(d, oo + 0x50 + 2 * i)) for i in range(8)]
            attrs = (
                [("m", lo & 1)]
                + [("x", lo >> i & 1) for i in range(1, 9)]
                + [("pos", lo >> 9 & 3), ("nrm", lo >> 11 & 3), ("clr", lo >> 13 & 3), ("clr1", lo >> 15 & 3)]
                + [(i, hi >> 2 * i & 3) for i in range(8)]
            )
            nbt = vat[0] >> 9 & 1 and vat[0] >> 31
            p = oo + 0x24 + u32(d, oo + 0x2C)
            end = p + u32(d, oo + 0x28)
            slots, tri = {}, []
            while p < end:
                op = d[p]
                if op == 0:
                    p += 1
                    continue
                if op in (0x20, 0x28, 0x30, 0x38):
                    if op == 0x20:
                        slots[(u16(d, p + 3) & 0xFFF) // 12] = u16(d, p + 1)
                    p += 5
                    continue
                n, prim = u16(d, p + 1), op & 0xF8
                p += 3
                vs = []
                for _ in range(n):
                    v = {"node": single, "nrm": [0, 0, 1], "clr": [255] * 4, "uv": [[0, 0]] * 2}
                    for a, kind in attrs:
                        if not kind:
                            continue
                        if a in ("m", "x"):
                            if a == "m":
                                v["node"] = slots[d[p] // 3]
                            p += 1
                            continue
                        if kind == 1:
                            raise ValueError("direct data")
                        reps = 3 if a == "nrm" and nbt else 1
                        i = d[p] if kind == 2 else u16(d, p)
                        p += reps * (kind - 1)
                        if isinstance(a, int):
                            if a < 2:
                                v["uv"] = [uvs[a][i] if k == a else w for k, w in enumerate(v["uv"])]
                        elif a != "clr1":
                            v[a] = arr[a][i]
                    vs.append(v)
                if prim == 0x80:
                    tri += [vs[q + k] for q in range(0, n, 4) for k in (0, 1, 2, 0, 2, 3)]
                elif prim == 0x90:
                    tri += vs
                elif prim == 0x98:
                    tri += [
                        vs[k] for i in range(n - 2) for k in ((i, i + 1, i + 2) if i % 2 == 0 else (i + 1, i, i + 2))
                    ]
                elif prim == 0xA0:
                    tri += [vs[k] for i in range(1, n - 1) for k in (0, i, i + 1)]
                else:
                    raise ValueError("unknown shape")
            raw = b"".join(
                struct.pack(
                    "<H3f3f4B4f",
                    self.bone_of.get(v["node"], 0xFFFF),
                    *v["pos"],
                    *v["nrm"][:3],
                    *v["clr"],
                    *v["uv"][0][:2],
                    *v["uv"][1][:2],
                )
                for v in tri
            )
            out.append({"mat": self.material(mo), "xlu": xlu, "v": base64.b64encode(raw).decode()})
        return {"bones": len(self.bones), "meshes": out}

    def material(self, o):
        """The TEV registers, as the game's graphics chip would hold them, with the textures they read."""
        d = self.d
        tex, t = [], o + s32(d, o + 0x30)
        for i in range(u32(d, o + 0x2C)):
            q = t + 0x34 * i
            name = self.br.name(q + u32(d, q))
            tex.append({"name": self.texture(name), "wrap": [u32(d, q + 0x18), u32(d, q + 0x1C)]})
        bp, konst, regs, xf = {}, {}, {}, {}

        def run(p, n):
            end, mask = p + n, 0xFFFFFF
            while p < end:
                if d[p] == 0x61:
                    r, v = d[p + 1], int.from_bytes(d[p + 2 : p + 5], "big")
                    p += 5
                    if r == 0xFE:
                        mask = v
                        continue
                    if 0xE0 <= r <= 0xE7:
                        (konst if v & 0x800000 else regs)[r] = v & 0x7FFFFF
                    elif r == 0xF6 or 0xF7 <= r <= 0xFD:
                        bp[r] = bp.get(r, 0) & ~mask | v & mask
                    else:
                        bp[r] = bp.get(r, 0) & ~mask | v & mask
                    mask = 0xFFFFFF
                elif d[p] == 0x10:
                    c, a = u16(d, p + 1) + 1, u16(d, p + 3)
                    for i in range(c):
                        xf[a + i] = u32(d, p + 5 + 4 * i)
                    p += 5 + 4 * c
                else:
                    p += 1

        sh = o + s32(d, o + 0x28)
        run(sh + 32, 480)
        run(o + s32(d, o + 0x3C), 0x180)
        srts = []
        for i in range(len(tex)):
            srts.append([round(v, 5) for v in fl(d, o + 0x1B0 + 20 * i, 5)])
        chan = o + 0x3F0
        return {
            "name": self.br.name(o + u32(d, o + 8)),
            "tex": tex,
            "stages": d[sh + 12],
            "gens": [xf.get(0x1040 + i, 0) for i in range(d[o + 0x14])],
            "srt": srts,
            "bp": {str(k): v for k, v in bp.items()},
            "konst": {str(k): v for k, v in konst.items()},
            "regs": {str(k): v for k, v in regs.items()},
            "cull": u32(d, o + 0x18),
            "ctrl": [u32(d, chan + 12), u32(d, chan + 16)],
            "colour": list(d[chan + 4 : chan + 8]),
        }

    def texture(self, name):
        key = f"{self.br.path.stem}/{name}"
        if name in ("lm_0", "lm_1") or name.startswith("dummy_"):
            return name
        if key not in TEXTURES:
            if name not in self.br.dir.get("Textures(NW4R)", {}):
                return name
            TEXTURES[key] = decode(self.br, name)
        return key


TEXTURES = {}


def decode(br, name):
    return picture(Path(str(br.path) + ".d") / "Textures(NW4R)" / name)


def picture(path):
    with tempfile.TemporaryDirectory(dir=OUT) as t:
        subprocess.run(["wimgt", "decode", str(path), "-d", f"{t}/a.png", "-o", "-q"], check=True)
        im = Image.open(f"{t}/a.png").convert("RGBA")
        b = io.BytesIO()
        im.save(b, "PNG")
        return base64.b64encode(b.getvalue()).decode()


class Anim:
    def __init__(self, br, name):
        d, c = br.d, br.dir["AnmChr(NW4R)"][name]
        self.d = d
        five = u32(d, c + 8) >= 5
        h = c + 16 + 4 * (2 if five else 1) + 8
        self.frames, self.bones = u16(d, h), dict(br.group(c + u32(d, c + 16)))

    def key(self, o, form, f):
        d = self.d
        if form <= 3:
            n, keys = u16(d, o), []
            if form == 3:
                keys = [tuple(fl(d, o + 8 + 12 * i, 3)) for i in range(n)]
            else:
                step, base = fl(d, o + 8, 2)
                for i in range(n):
                    if form == 1:
                        w = u32(d, o + 16 + 4 * i)
                        t = w & 0xFFF
                        keys.append((w >> 24, base + step * (w >> 12 & 0xFFF), (t - (t & 0x800) * 2) / 32))
                    else:
                        q = o + 16 + 6 * i
                        keys.append((s16(d, q) / 32, base + step * u16(d, q + 2), s16(d, q + 4) / 256))
            if f <= keys[0][0]:
                return keys[0][1]
            for a, b in zip(keys, keys[1:]):
                if f <= b[0]:
                    n = b[0] - a[0]
                    t = (f - a[0]) / n
                    return (
                        a[1] * (2 * t**3 - 3 * t * t + 1)
                        + b[1] * (3 * t * t - 2 * t**3)
                        + n * (a[2] * (t**3 - 2 * t * t + t) + b[2] * (t**3 - t * t))
                    )
            return keys[-1][1]
        i = min(int(f), self.frames)
        if form == 6:
            return fl(d, o + 4 * i, 1)[0]
        step, base = fl(d, o, 2)
        return base + step * (d[o + 8 + i] if form == 4 else u16(d, o + 8 + 2 * i))

    def srt(self, bone, f, model):
        if bone not in self.bones:
            return None
        d, e = self.d, self.bones[bone]
        flags, p, out = u32(d, e + 4), e + 8, []
        for k, (iso, use, ex, fix, shift, mask, default) in enumerate(
            ((4, 7, 22, 13, 25, 3, 1.0), (5, 8, 23, 16, 27, 7, 0.0), (6, 9, 24, 19, 30, 3, 0.0))
        ):
            if flags >> use & 1:
                out.append(model[k])
                continue
            if not flags >> ex & 1:
                out.append([default] * 3)
                continue
            v = []
            for a in range(3):
                if flags >> iso & 1 and a:
                    v.append(v[0])
                    continue
                v.append(
                    fl(d, p, 1)[0] if flags >> (fix + a) & 1 else self.key(e + u32(d, p), flags >> shift & mask, f)
                )
                p += 4
            out.append(v)
        return out


flat = lambda ms: [[round(v, 4) for r in m for v in r] for m in ms]


def animations():
    """The animation lists of the instruments: for each, the file and name of every animation, in order."""
    table, o = [], 0x80509230
    while text(u32(at(o, 4), 0)).startswith("G3D/"):
        table.append((Path(text(u32(at(o, 4), 0))).stem, text(u32(at(o + 4, 4), 0))))
        o += 12

    def entry(a):  # two flags around an animation number, then -1.0
        b = at(a - 4, 16)
        if len(b) < 16:
            return None
        v = struct.unpack(">4I", b)
        return v[1] if v[0] in (0, 1) and v[1] < len(table) and v[2] < 3 and v[3] == 0xBF800000 else None

    lists, a = [], 0x80570000
    while a < 0x80595000:
        if entry(a) is None:
            a += 4
            continue
        run = [table[u32(at(a - 20, 4), 0)]] if u32(at(a - 20, 4), 0) < len(table) else []
        while entry(a) is not None:
            run.append(table[entry(a)])
            a += 20
        if len(run) > 4:
            lists.append(run)
    return lists


def main():
    models = {}
    body = Brres(KOKESHI / "G3D/WM_body_B.brres")
    for n in ("B_S1", "B_N1", "B_L1"):
        models[n] = Model(body, n).export()
    skeleton = Model(body, "B_N1")
    heads = Brres(KOKESHI / "G3D/WM_head_Tetori.brres")
    for i in range(7):
        models[f"tute{i}-body"] = Model(Brres(KOKESHI / f"G3D/WM_body_Tetori{i}.brres"), f"Tetori0{i}_body").export()
        h = Model(
            heads, f"Tetori0{i}_face" if f"Tetori0{i}_face" in heads.dir["3DModels(NW4R)"] else f"Tetori0{i}_head"
        )
        for part in ("head", "face"):
            h = Model(heads, f"Tetori0{i}_{part}")
            models[f"tute{i}-{part}"] = {**h.export(), "rest": flat(h.world())}
    sets, static = {}, {p.name: p for p in (STATIC / "G3D").glob("*.brres")}
    lower = {k.lower(): v for k, v in static.items()}
    base = (STATIC / "Excel/Anim/BaseSetting.exbin").read_bytes()
    setting = (STATIC / "Excel/Anim/JacketSetting.exbin").read_bytes()
    instruments, lists = [], animations()
    for i in range(67):
        name = FILES.get(SETS[i], SETS[i])
        files = {p.stem.lower(): p for p in ANIMS.rglob("*.brres")}
        have = {}
        for file in (RELATIVES.get(name), name):
            if file:
                br = sets.setdefault(file, Brres(files[file.lower()]))
                have = have | {n.lower(): (n, br) for n in br.dir["AnmChr(NW4R)"]}
        # Instruments without a resting animation of their own borrow another's: the game's lists say whose.
        mine = max(lists, key=lambda x: sum(n.split("_")[0].lower() == SETS[i].lower() for _, n in x[1:]) / len(x))
        if not any(n.split("_")[0].lower() == SETS[i].lower() for _, n in mine):
            mine = []
        for file, n in mine:
            if file.lower() in files:
                br = sets.setdefault(file, Brres(files[file.lower()]))
                have.setdefault(n.lower(), (n, br))
        poses = []
        props = []
        for r in ROWS[i]:
            f, m, off, joint = PARTS[r]
            a = Brres(lower[f.lower()])
            m = {n.lower(): n for n in a.dir["3DModels(NW4R)"]}[m.lower()]
            key = f"{a.path.stem}/{m}"
            md = Model(a, m)
            if key not in models:
                models[key] = {**md.export(), "rest": flat(md.world())}
            props.append((key, joint, off, a, md))
        if i in HEADS:
            a = Brres(lower[HEADS[i][0].lower()])
            md = Model(a, HEADS[i][1])
            models[f"{a.path.stem}/{md.name}"] = {**md.export(), "rest": flat(md.world())}
        for k, kinds in enumerate(
            (("wait",), ("wait_center", "play_wait", "perform1_w", "wait"), ("pose",), ("jump",), ("turn_L", "turn_R"))
        ):
            o = 0x10 + i * 0x154 + k * 0x44
            want, frame = setting[o : o + 64].split(b"\0")[0].decode(), fl(setting, o + 64, 1)[0]
            if want == "auto":
                found = [
                    n
                    for kind in kinds
                    for _, n in mine
                    if n.lower().endswith("_" + kind.lower())
                    and n.count("_") == kind.count("_") + 1
                    and n.lower() in have
                ]
                found += [
                    have[n][0]
                    for kind in kinds
                    for n in have
                    if n.endswith("_" + kind.lower()) and n.count("_") == kind.count("_") + 1
                ]
                want = found[0] if found else next(n for n, _ in have.values() if n.endswith("wait"))
            kind = want.split("_", 1)[1] if "_" in want else want
            if want.lower() not in have:
                other = next(
                    (
                        b
                        for p in files.values()
                        for b in [sets.setdefault(p.stem, Brres(p))]
                        if want in b.dir["AnmChr(NW4R)"]
                    ),
                    None,
                )
                print(SETS[i], want, "->", other.path.stem if other else "missing")
                if other:
                    have[want.lower()] = (want, other)
                else:
                    want = next(n for n, _ in have.values() if n.endswith("wait"))
            an = Anim(have[want.lower()][1], have[want.lower()][0])
            frame = min(frame, an.frames - 1)
            pose = {
                "name": want,
                "joints": flat(skeleton.world(an, frame, (0, 4.5, 0) if u32(base, 0x50 + 0x50 * i) else None)),
                "parts": {},
            }
            for key, joint, off, a, md in props:
                own = [n for n in a.dir.get("AnmChr(NW4R)", {}) if n.lower().endswith("_" + kind.lower())]
                if len(own) == 1:
                    oa = Anim(a, own[0])
                    pose["parts"][key] = flat(md.world(oa, min(frame, oa.frames - 1)))
            poses.append(pose)
        # Carried instruments stand centred; the others have a turn and a place of their own (0x80596220).
        held = u32(base, 0x50 + 0x50 * i) != 0
        turn, x, z = (0, 0, 0) if held else fl(at(0x80596220 + 0xA0 * i, 12), 0, 3)
        instruments.append(
            {
                "poses": poses,
                "turn": turn,
                "at": [x, -6, z],
                "parts": [{"model": key, "joint": j, "offset": off} for key, j, off, _, _ in props],
                "outfit": OUTFITS.get(i, "Wear00"),
                **({"head": f"{Path(HEADS[i][0]).stem}/{HEADS[i][1]}"} if i in HEADS else {}),
            }
        )
    clothes = Brres(KOKESHI / "G3D/clothes.brres")
    for n in clothes.dir["Textures(NW4R)"]:
        if n.count("_") == 1 or n.endswith("_g"):
            TEXTURES[n] = decode(clothes, n)
    for n in ("lm_0", "lm_1"):
        TEXTURES[n] = picture(STATIC / f"{n}.bti")
    eyes = [n for n in heads.dir.get("Textures(NW4R)", {}) if "eye" in n]
    for n in eyes:
        TEXTURES[n] = decode(heads, n)
    out = {"models": models, "instruments": instruments, "colours": COLOURS, "suits": SUITS, "textures": TEXTURES}
    b = gzip.compress(json.dumps(out, separators=(",", ":")).encode(), 9, mtime=0)
    (OUT / "models.json.gz").write_bytes(b)
    print(len(models), "models,", len(TEXTURES), "textures,", len(b) // 1024, "KB")


main()
