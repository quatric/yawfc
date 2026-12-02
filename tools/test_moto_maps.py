"""python3 tools/test_moto_maps.py"""
import struct
import zlib

from moto_maps import entries, maps, u8_file


def pack(items):
    """A content pack of (stored raw?, data) entries."""
    body, index = b"", b""
    for raw, data in items:
        blob = data if raw else zlib.compress(data)
        index += struct.pack(">III", len(data), len(body), 0)
        body += struct.pack(">I", len(blob) + 4) + bytes([0 if raw else 1]) + b"\xde\xc0\xde" + blob
    return struct.pack(">III", 1000, len(items), 12) + index + body


def u8(name, data):
    names = b"\0" + name.encode() + b"\0"
    nodes = struct.pack(">III", 0x01000000, 0, 2) + struct.pack(">III", 1, 0x20 + 24 + len(names), len(data))
    return b"\x55\xaa\x38\x2d" + struct.pack(">III", 0x20, 24 + len(names), 0x20 + 24 + len(names)) + bytes(16) \
        + nodes + names + data


small = struct.pack(">II", 0x678, 0x6BD0) + bytes(60)
items = [(True, bytes(5000))] * 30 + [(True, small), (False, small), (False, bytes(5000)), (True, small)]
p = pack(items)
assert [len(e) for e in entries(p)][30:] == [len(small), len(small), 5000, len(small)]
assert [i for i, _ in maps(p)] == [30, 31, 33], "entries of a map's size and header at ids 22-99"
assert u8_file(u8("content.dat", p), "content.dat") == p
print("ok")
