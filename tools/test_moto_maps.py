"""python3 tools/test_moto_maps.py"""

import struct
import zlib

from moto_maps import LEVEL, levels, name_hash, u8_file

# The USA content.dat lists datapack/ancestorframes.bin first, under this hash.
assert name_hash("datapack/ancestorframes.bin") == 0x3D9C144C
assert name_hash("ab") == (2 * 97 + 36000 * 98) & 0xFFFFFFFF


def pack(items):
    """A content pack of (name, stored raw?, data) entries."""
    body, index = b"", b""
    for name, raw, data in items:
        blob = data if raw else zlib.compress(data)
        index += struct.pack(">III", len(data), len(body), name_hash(name))
        body += struct.pack(">I", len(blob) + 4) + bytes([0 if raw else 1]) + b"\xde\xc0\xde" + blob
    return struct.pack(">III", 1000, len(items), 12) + index + body


def u8(name, data):
    names = b"\0" + name.encode() + b"\0"
    nodes = struct.pack(">III", 0x01000000, 0, 2) + struct.pack(">III", 1, 0x20 + 24 + len(names), len(data))
    return (
        b"\x55\xaa\x38\x2d"
        + struct.pack(">III", 0x20, 24 + len(names), 0x20 + 24 + len(names))
        + bytes(16)
        + nodes
        + names
        + data
    )


level = b"\x01\x03" + bytes(10) + b"\x02" + bytes(100)
p = pack(
    [
        ("datapack/g3d/hero.brres", True, bytes(500)),
        (LEVEL % 31, False, level),
        (LEVEL % 60, True, level),
        (LEVEL % 7, True, b"not a level"),
    ]
)
assert [i for i, _ in levels(p)] == [31, 60], "levels found by name, other files skipped"
assert dict(levels(p))[31] == level
assert u8_file(u8("content.dat", p), "content.dat") == p
print("ok")
