"""Extract MotoHeroz's track maps from the game's own data, for the server's online events.

The game asks the server for the level of every online event and shows an empty one (a blue screen with a
timer) when it gets none, so the server sends the map of the event's track. Those maps are the game's, so they
are not in this repository: run this once on your copy and put the output folder next to wwfc as motoheroz/maps/.

    python3 tools/moto_maps.py "MotoHeroz (USA) (WiiWare).wad" motoheroz/maps --common-key common-key.bin
    python3 tools/moto_maps.py 00000002.app motoheroz/maps          (a WAD's already unpacked big content)

content.dat is a pack: u32 1000, u32 count, u32 12, then count x (u32 size, u32 offset, u32 checksum), then the
entries at 12 + 12 * count + offset, each one u32 stored length, 01 or 00, DE C0 DE, and the data (zlib if the
flag is 1). Entries have no names; the track maps sit at their track id (30-49, 52-72, 77-96 and a few more),
small files that start with a big-endian u32 size and a u32 offset.
"""
import argparse
import os
import struct
import sys
import zlib

MAP_IDS = range(22, 100)
MAX_MAP = 1024  # the real maps are 80-660 bytes; everything bigger in that range is a model or a texture


def u8_file(b, name):
    """The data of one file in a U8 archive."""
    off, _, _ = struct.unpack_from(">III", b, 4)
    n = struct.unpack_from(">I", b, off + 8)[0]
    names = off + 12 * n
    for i in range(1, n):
        t, data, size = struct.unpack_from(">III", b, off + 12 * i)
        end = b.index(b"\0", names + (t & 0xFFFFFF))
        if t >> 24 == 0 and b[names + (t & 0xFFFFFF):end].decode("latin1") == name:
            return b[data:data + size]
    raise KeyError(name)


def entries(pack):
    """Every entry of a content pack, decoded, in index order."""
    magic, n, stride = struct.unpack_from(">III", pack, 0)
    if magic != 1000 or stride != 12:
        raise ValueError("not a MotoHeroz content pack")
    base = 12 + 12 * n
    for i in range(n):
        _, off, _ = struct.unpack_from(">III", pack, 12 + 12 * i)
        p = base + off
        length = struct.unpack_from(">I", pack, p)[0]
        data = pack[p + 8:p + 4 + length]
        yield zlib.decompressobj().decompress(data) if pack[p + 4] == 1 else data


def maps(pack):
    """(track id, map) for the entries that look like track maps."""
    for i, data in enumerate(entries(pack)):
        if i in MAP_IDS and 8 <= len(data) <= MAX_MAP and struct.unpack_from(">I", data, 0)[0] > len(data):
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
    for i, data in maps(content_of(a.src, a.common_key)):
        with open(os.path.join(a.out, "%04d.bin" % i), "wb") as f:
            f.write(data)
        n += 1
    print("wrote %d track maps to %s" % (n, a.out))


if __name__ == "__main__":
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    main()
