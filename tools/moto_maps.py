"""Extract MotoHeroz's track levels from the game's own data, for the server's online events.

An online event races on track id N (below 5000): the game asks the server for that level and loads the reply in
place of datapack/gen/tile/map/%04u.bin, so the server must send the game's own file (the game shows an empty
blue level with a timer otherwise). Those files are the game's, so they are not in this repository: run this once
on your copy and put the output folder next to wwfc as motoheroz/maps/.

    python3 tools/moto_maps.py "MotoHeroz (USA) (WiiWare).wad" motoheroz/maps --common-key common-key.bin
    python3 tools/moto_maps.py 00000002.app motoheroz/maps          (a WAD's already unpacked big content)

content.dat is a pack: u32 1000, u32 count, u32 12, then count x (u32 size, u32 offset, u32 name hash), then the
entries at 12 + 12 * count + offset, each one u32 stored length, 01 or 00, DE C0 DE, and the data (zlib if the
flag is 1). The name hash is the game's own (name_hash below). A level starts with 01 03 (version 1, 3), then
chunks; byte 12 is its world.
"""

import argparse
import os
import struct
import sys
import zlib

LEVEL = "datapack/gen/tile/map/%04u.bin"
LEVEL_IDS = range(5000)  # ids from 5000 up are the online level itself


def name_hash(name):
    """The pack's hash of a file name: sum of each signed byte times a multiply-with-carry sequence seeded with
    the name's length."""
    s = name.encode()
    m, h = len(s), 0
    for i, c in enumerate(s):
        h = (h + m * (c - 256 if c > 127 else c)) & 0xFFFFFFFF
        if i + 1 < len(s):
            m = ((m >> 16) + (m & 0xFFFF) * 18000) & 0xFFFFFFFF
    return h


def u8_file(b, name):
    """The data of one file in a U8 archive."""
    off, _, _ = struct.unpack_from(">III", b, 4)
    n = struct.unpack_from(">I", b, off + 8)[0]
    names = off + 12 * n
    for i in range(1, n):
        t, data, size = struct.unpack_from(">III", b, off + 12 * i)
        end = b.index(b"\0", names + (t & 0xFFFFFF))
        if t >> 24 == 0 and b[names + (t & 0xFFFFFF) : end].decode("latin1") == name:
            return b[data : data + size]
    raise KeyError(name)


def files(pack):
    """{name hash: decoded data} for every entry of a content pack."""
    magic, n, stride = struct.unpack_from(">III", pack, 0)
    if magic != 1000 or stride != 12:
        raise ValueError("not a MotoHeroz content pack")
    base = 12 + 12 * n
    out = {}
    for i in range(n):
        _, off, h = struct.unpack_from(">III", pack, 12 + 12 * i)
        p = base + off
        length = struct.unpack_from(">I", pack, p)[0]
        data = pack[p + 8 : p + 4 + length]
        out[h] = zlib.decompressobj().decompress(data) if pack[p + 4] == 1 else data
    return out


def levels(pack):
    """(track id, level) for every track level in the pack."""
    by_hash = files(pack)
    for i in LEVEL_IDS:
        data = by_hash.get(name_hash(LEVEL % i))
        if data is not None and data[:2] == b"\x01\x03":
            yield i, data


def content_of(path, common_key):
    data = open(path, "rb").read()
    if data[:4] == b"\x55\xaa\x38\x2d":
        return u8_file(data, "content.dat")
    if not common_key:
        sys.exit("a WAD needs --common-key")
    from wfc_dump import wad_contents  # needs pycryptodome

    for _, _, c in wad_contents(data, [open(common_key, "rb").read()]):
        if c[:4] == b"\x55\xaa\x38\x2d":
            try:
                return u8_file(c, "content.dat")
            except KeyError:
                pass
    sys.exit("no content.dat in " + path)


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("src", help="the game's .wad, or its unpacked 00000002.app")
    ap.add_argument("out", help="folder to write <track id>.bin files into (motoheroz/maps)")
    ap.add_argument("--common-key", help="16-byte Wii common key file (for a .wad)")
    a = ap.parse_args()
    os.makedirs(a.out, exist_ok=True)
    n = 0
    for i, data in levels(content_of(a.src, a.common_key)):
        with open(os.path.join(a.out, "%04d.bin" % i), "wb") as f:
            f.write(data)
        n += 1
    print("wrote %d track levels to %s" % (n, a.out))


if __name__ == "__main__":
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    main()
