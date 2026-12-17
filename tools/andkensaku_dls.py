"""Build DLS1 update data for And-Kensaku (Wii, RK3J) into dlc/RVL-RK3J/ (the game sends gamecd "RVL-RK3J").

python3 tools/andkensaku_dls.py <dir with Double00-02.tr2, Misc.tr2, Phrase.tr2, Puzzle.tr2> [--serial YYYYMMDDSS]

The source files are the disc's upd/*.tr2 (or edited copies). From the game's main.dol (net.c, word_update.c):
- The game lists DLS1 files (passwd u2LWbmTFr6ANKVQt, empty attrs) and takes a serial only if every file of a
  group is there as "<serial>_<name>": words = Double00-02.tr2 + Misc.tr2.rz, phrases = Sign.dat +
  Phrase.tr2.rz + Puzzle.tr2.rz. It updates only when the phrase serial is newer than the save's, and the
  words only when their serial is newer too and not newer than the phrase serial.
- Sign.dat: HMAC-SHA1 of each full-size .tr2 (Double00, 01, 02, Misc, Phrase, Puzzle), 20 bytes each, with
  per-file keys from the game, padded to 0x4000.
- .rz: "SGRZ", SHA-1 of the bytes after 0x20, 8 unused bytes, then an LZ10 stream. The game decompresses it in
  place at the end of a buffer of the file's maximum size and zero-fills the rest.
- Phrase.tr2's PHRASE_UPDATE_CONTENT is the update notes the game shows (--notes).
- Misc.tr2 keeps the word serial (record "Serial", UINT32 LE) and Phrase.tr2 the phrase serial (record
  "PHRASE_SERIAL", 10-character string); both are set to the new serial.
"""

import argparse
import datetime
import hashlib
import hmac
import os
import struct

from tr2 import Tr2

# (download name, file name, maximum size, group): wordUpdate table at 0x8049fdb0
FILES = [
    ("Sign.dat", "Sign.dat", 0x4000, 0),
    ("Double00.tr2", "Double00.tr2", 0x240000, 1),
    ("Double01.tr2", "Double01.tr2", 0x240000, 1),
    ("Double02.tr2", "Double02.tr2", 0x240000, 1),
    ("Misc.tr2.rz", "Misc.tr2", 0x180000, 1),
    ("Phrase.tr2.rz", "Phrase.tr2", 0x1A0000, 0),
    ("Puzzle.tr2.rz", "Puzzle.tr2", 0x1A0000, 0),
]
# HMAC keys of files 1-6: the words at 0x804a00a0 XORed with 95**5 (wordUpdateCheckSignature)
SIGN_KEYS = [
    bytes.fromhex(k)
    for k in (
        "364a80662b0ce163a0823662de3c8ed1",
        "c66eb6aa7bbceacb120c1562800ad087",
        "0b12eec869fecf48f9bb91c09a663ae3",
        "4c3302ff5c67cd83e10f1f758dc39f46",
        "6ac705da746a4072b8f55948d393a93b",
        "850cfdcbbd41a8befc69b471197a6af3",
    )
]


def lz10(data):
    """Nintendo LZ10 (greedy, 3-byte hash chains)."""
    out = bytearray([0x10]) + struct.pack("<I", len(data))[:3]
    heads, i, n = {}, 0, len(data)
    while i < n:
        flag_at, flags = len(out), 0
        out.append(0)
        for bit in range(8):
            if i >= n:
                break
            best_len = best_dist = 0
            for j in reversed(heads.get(data[i : i + 3], [])[-64:]):
                if i - j > 0x1000:
                    break
                k = 0
                while k < 18 and i + k < n and data[j + k] == data[i + k]:
                    k += 1
                if k > best_len:
                    best_len, best_dist = k, i - j
                    if k == 18:
                        break
            step = best_len if best_len >= 3 else 1
            if best_len >= 3:
                flags |= 0x80 >> bit
                out += bytes([(best_len - 3) << 4 | (best_dist - 1) >> 8, (best_dist - 1) & 0xFF])
            else:
                out.append(data[i])
            for p in range(i, i + step):
                heads.setdefault(data[p : p + 3], []).append(p)
            i += step
        out[flag_at] = flags
    return bytes(out)


def rz(raw, maxsize):
    """.rz file for raw data, checked against the game's in-place decompression."""
    body = raw.rstrip(b"\0")  # the game zero-fills what the stream does not cover
    stream = lz10(body)
    data = b"SGRZ" + hashlib.sha1(stream).digest() + bytes(8) + stream
    assert len(data) <= maxsize, "compressed file larger than the game's buffer"
    # The game feeds the stream in 0x400-byte chunks from (end of buffer - file size + 0x20) and fails once its
    # output passes the start of the chunk just read. Output after a chunk is at most what that chunk can expand to.
    start = maxsize - len(data) + 0x20
    for k in range(0, len(stream), 0x400):
        produced = min(len(body), lz10_output_after(stream, k + 0x400))
        assert produced <= start + k, "stream would overrun itself in the game's buffer"
    return data


def lz10_output_after(stream, consumed):
    """Bytes an LZ10 stream has produced once `consumed` of its bytes were read."""
    i, out, n = 4, 0, min(consumed, len(stream))
    while i < n:
        flags = stream[i]
        i += 1
        for bit in range(8):
            if i >= n:
                break
            if flags & 0x80 >> bit:
                out += (stream[i] >> 4) + 3
                i += 2
            else:
                out += 1
                i += 1
    return out


def build(src, out, serial, notes=None):
    tables = {}
    for _, name, maxsize, _ in FILES[1:]:
        data = open(os.path.join(src, name), "rb").read()
        assert data[:4] == b".tr2" and len(data) <= maxsize, f"{name}: not a .tr2 or too large"
        tables[name] = Tr2(data)
    tables["Misc.tr2"]["Serial"].values[1] = [serial]
    tables["Phrase.tr2"]["PHRASE_SERIAL"].values[1] = str(serial)
    if notes is not None:  # shown by the game after it installs the update (numbered lines, like the disc's test text)
        tables["Phrase.tr2"]["PHRASE_UPDATE_CONTENT"].values[1] = notes
    # signed and stored full-size, as on the disc
    tr2 = {name: t.build(maxsize) for (_, name, maxsize, _), t in zip(FILES[1:], tables.values())}
    sign = b"".join(hmac.new(k, tr2[n], hashlib.sha1).digest() for k, (_, n, _, _) in zip(SIGN_KEYS, FILES[1:]))
    os.makedirs(out, exist_ok=True)
    listing = []
    for dl, name, maxsize, _ in FILES:
        data = sign.ljust(0x4000, b"\0") if name == "Sign.dat" else tr2[name]
        if dl.endswith(".rz"):
            data = rz(bytes(data), maxsize)
        fname = f"{serial}_{dl}"
        with open(os.path.join(out, fname), "wb") as f:
            f.write(data)
        listing.append(f"{fname}\t\t\t\t\t{len(data)}")
        print(fname, len(data))
    with open(os.path.join(out, "_list.txt"), "w", newline="") as f:
        f.write("\r\n".join(listing) + "\r\n")


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("src", help="folder with Double00-02.tr2, Misc.tr2, Phrase.tr2 and Puzzle.tr2")
    ap.add_argument("--out", default=os.path.join(os.path.dirname(__file__), "..", "dlc", "RVL-RK3J"))
    ap.add_argument(
        "--serial",
        type=int,
        default=int(datetime.date.today().strftime("%Y%m%d01")),
        help="YYYYMMDDSS, newer than any earlier update (default: today's first)",
    )
    ap.add_argument("--notes", help="text file with the update notes the game shows after updating")
    a = ap.parse_args()
    assert 2010040601 < a.serial < 1 << 32, "serial must be YYYYMMDDSS and newer than the disc's 2010040601"
    build(a.src, a.out, a.serial, open(a.notes, encoding="utf-8").read().rstrip("\n") if a.notes else None)


if __name__ == "__main__":
    main()
