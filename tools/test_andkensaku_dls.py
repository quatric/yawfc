"""python3 tools/test_andkensaku_dls.py"""
import hashlib
from andkensaku_dls import lz10, rz, set_record
from wfc_dump import lz_decompress

for raw in (b"", b"ABCD" * 300 + bytes(range(256)) * 4, bytes(5000)):
    assert lz_decompress(lz10(raw)) == raw or (raw == b"" and lz10(raw) == b"\x10\0\0\0")
r = rz(b".tr2" + b"xyz" * 900 + bytes(100), 0x4000)
assert r[:4] == b"SGRZ" and r[4:24] == hashlib.sha1(r[0x20:]).digest() and lz_decompress(r[0x20:]) == b".tr2" + b"xyz" * 900
d = bytearray(b"..Serial".ljust(0x32, b"\0") + b"jajp" + bytes(0x100))
set_record(d, "Serial", b"\x01\x02\x03\x04")
assert d[2 + 0x8C:2 + 0x90] == b"\x01\x02\x03\x04"
print("ok")
