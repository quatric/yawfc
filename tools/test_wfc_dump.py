"""python3 tools/test_wfc_dump.py"""

from wfc_dump import LETTERFORM, WII_CODE, is_dol, lz_decompress, unwrap, yaz0_decompress

assert (
    yaz0_decompress(b"Yaz0" + (12).to_bytes(4, "big") + bytes(8) + bytes([0xF0]) + b"ABCD" + bytes([0x60, 0x03]))
    == b"ABCD" * 3
)
assert [
    WII_CODE.search(p) is not None for p in ("rels/StaticR.rel", "a.REL.szs", "main.dol", "moduleA.rso", "x.arc")
] == [True, True, True, True, False]

# "ABCD" as literals, then one back-reference of 8 bytes at distance 4
assert lz_decompress(bytes([0x10, 12, 0, 0, 0x08]) + b"ABCD" + bytes([0x50, 0x03])) == b"ABCD" * 3
assert lz_decompress(bytes([0x11, 12, 0, 0, 0x08]) + b"ABCD" + bytes([0x70, 0x03])) == b"ABCD" * 3
# code that only looks like a header (Thumb push {r4,lr}) is left alone
assert lz_decompress(bytes.fromhex("10b5041c") + bytes(64)) is None
# WAD contents: LZ77-tagged streams are unwrapped; a DOL is told apart by text0 at 0x100 and a MEM1 entry point
assert unwrap(b"LZ77" + bytes([0x10, 12, 0, 0, 0x08]) + b"ABCD" + bytes([0x50, 0x03])) == b"ABCD" * 3
dol = bytearray(0x200)
dol[2], dol[0xE0] = 1, 0x80
assert is_dol(bytes(dol)) and not is_dol(bytes(0x200))
# Message Board letterform files (Mario Kart Wii: letter_LZ.bin, thumbnail_LZ.bin)
assert [bool(LETTERFORM.search(n)) for n in ("letter_LZ.bin", "thumbnail_LZ.bin", "thumb_jp_m.bin", "letter.txt")] == [
    True,
    True,
    False,
    False,
]
print("ok")
