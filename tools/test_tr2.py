"""python3 tools/test_tr2.py"""

import struct
from tr2 import Tr2


def section(name, typ, cells):
    """A raw section: header, index, values (text NUL-terminated), padded to 0x10."""
    h = bytearray(0x80)
    h[0 : len(name)], h[0x30:0x34], h[0x40 : 0x40 + len(typ)] = name, b"jajp", typ
    h[0x7C:0x80] = struct.pack("<I", len(cells))
    index, pool, start = b"", b"", 0x80 + 12 * len(cells)
    for i, (value, stored) in enumerate(cells, 1):
        index += struct.pack("<3I", i, start + len(pool), len(value))
        pool += stored
    out = bytes(h) + index + pool
    return out + bytes(-len(out) % 0x10)


arr = b"\xff\xff" + struct.pack("<2H", 8, 10) + b"\xff\xff" + b"a\0bc\0"
secs = [
    section(b"HITS", b"UINT16", [(b"\x01\x00\x02\x00", b"\x01\x00\x02\x00"), (b"", b"")]),
    section(b"WORDS", b"UTF-8", [(b"xy", b"xy\0"), (arr[:-1], arr)]),
]
head = bytearray(b".tr2\0\0\xdb\x07" + bytes(0x30)) + struct.pack("<II", 0x40, len(secs))
at, table, body = 0x40 + 0x14 * len(secs), b"", b""
at += -at % 0x10
for i, s in enumerate(secs):
    table += struct.pack("<5I", i, at + len(body), 0x14, len(s), len(s))
    body += s
raw = bytes(head) + table + bytes(-(0x40 + 0x14 * len(secs)) % 0x10) + body + bytes(64)

t = Tr2(raw)
assert t.build() == raw  # untouched: byte for byte
assert t["HITS"].values == {1: [1, 2], 2: []} and t["WORDS"].values == {1: "xy", 2: ["a", "bc"]}
t["HITS"].values[1] = [7, 8, 9]  # grows: WORDS moves along
t["WORDS"].values[3] = ["日本", ""]
u = Tr2(t.build())
assert u["HITS"].values[1] == [7, 8, 9] and u["WORDS"].values == {1: "xy", 2: ["a", "bc"], 3: ["日本", ""]}
print("ok")
