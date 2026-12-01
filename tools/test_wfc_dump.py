"""python3 tools/test_wfc_dump.py"""
from wfc_dump import WII_CODE, lz_decompress, yaz0_decompress

assert yaz0_decompress(b"Yaz0" + (12).to_bytes(4, "big") + bytes(8) + bytes([0xF0]) + b"ABCD" + bytes([0x60, 0x03])) \
    == b"ABCD" * 3
assert [WII_CODE.search(p) is not None for p in ("rels/StaticR.rel", "a.REL.szs", "main.dol", "moduleA.rso", "x.arc")] \
    == [True, True, True, True, False]

# "ABCD" as literals, then one back-reference of 8 bytes at distance 4
assert lz_decompress(bytes([0x10, 12, 0, 0, 0x08]) + b"ABCD" + bytes([0x50, 0x03])) == b"ABCD" * 3
assert lz_decompress(bytes([0x11, 12, 0, 0, 0x08]) + b"ABCD" + bytes([0x70, 0x03])) == b"ABCD" * 3
# code that only looks like a header (Thumb push {r4,lr}) is left alone
assert lz_decompress(bytes.fromhex("10b5041c") + bytes(64)) is None
print("ok")
