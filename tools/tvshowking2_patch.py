"""Patch TV Show King 2 (WiiWare) to trust this server's certificate for gold.gameloft.com.

The game only talks to https://gold.gameloft.com/ and checks the server against its own root CA, the 1999
Entrust.net 2048 root stored LZMA-compressed as data/RootCA/gameloftca.cer in its data content. This swaps that file
for your CA, so the game's code stays untouched, and writes a fakesigned WAD (install it with a WAD manager on a
console whose IOS accepts fakesigned titles, as for any patched WAD).

    python3 tools/tvshowking2_patch.py "TV Show King 2 (USA) (WiiWare).wad" patched.wad --common-key common-key.bin \
        --ca tvshowking2-ca.pem

Needs pycryptodome.
"""

import argparse
import hashlib
import lzma
import ssl
import struct
import sys

from Crypto.Cipher import AES

CA_PATH = "data/RootCA/gameloftca.cer"


def up(x, a=0x40):
    return (x + a - 1) & ~(a - 1)


def lzma_alone(data):
    """The game's file format: LZMA "alone" header with the real size (Python writes -1), then the stream."""
    filt = {"id": lzma.FILTER_LZMA1, "dict_size": 1 << 23, "lc": 3, "lp": 0, "pb": 2}
    return b"\x5d" + struct.pack("<IQ", 1 << 23, len(data)) + lzma.compress(data, lzma.FORMAT_RAW, filters=[filt])


def u8_replace(arc, path, data):
    """Point one file of a U8 archive at new data appended to its end; None if the file is not there."""
    root = struct.unpack_from(">I", arc, 4)[0]
    n = struct.unpack_from(">I", arc, root + 8)[0]
    names = root + 12 * n
    stack = [(n, "")]  # (end node, folder path)
    for i in range(1, n):
        node = root + 12 * i
        t, off, size = struct.unpack_from(">III", arc, node)
        while i >= stack[-1][0]:
            stack.pop()
        nm = arc[names + (t & 0xFFFFFF) : arc.index(b"\0", names + (t & 0xFFFFFF))].decode("latin1")
        p = (stack[-1][1] + "/" + nm).lstrip("/")
        if t >> 24:
            stack.append((size, p))
        elif p == path:
            out = bytearray(arc) + bytes(up(len(arc), 32) - len(arc))
            struct.pack_into(">II", out, node + 4, len(out), len(data))
            return bytes(out + data)
    return None


def fakesign(tmd):
    """Zero the signature and pick a minor version that makes the TMD's SHA-1 start with 00 (the trucha bug)."""
    tmd = bytearray(tmd)
    tmd[4:0x104] = bytes(0x100)
    for v in range(0x10000):
        struct.pack_into(">H", tmd, 0x1E2, v)
        if hashlib.sha1(tmd[0x140:]).digest()[0] == 0:
            return bytes(tmd)
    raise RuntimeError("could not fakesign the TMD")


def patch(wad, ckey, ca_der):
    hdr, typ, ver, cert, crl, tik, tmd, _, foot = struct.unpack_from(">IHHIIIIII", wad, 0)
    o = up(hdr)
    certs, o = wad[o : o + cert], up(o + cert)
    crls, o = wad[o : o + crl], up(o + crl)
    ticket, o = wad[o : o + tik], up(o + tik)
    m, o = bytearray(wad[o : o + tmd]), up(o + tmd)
    tkey = AES.new(ckey, AES.MODE_CBC, ticket[0x1DC:0x1E4] + bytes(8)).decrypt(ticket[0x1BF:0x1CF])

    data, done = b"", False
    for i in range(struct.unpack_from(">H", m, 0x1DE)[0]):
        rec = 0x1E4 + 36 * i
        _, idx, _, size = struct.unpack_from(">IHHQ", m, rec)
        enc = wad[o : o + up(size, 16)]
        o = up(o + up(size, 16))
        iv = struct.pack(">H", idx) + bytes(14)
        plain = AES.new(tkey, AES.MODE_CBC, iv).decrypt(enc)[:size]
        if i == 0 and hashlib.sha1(plain).digest() != m[rec + 16 : rec + 36]:
            sys.exit("the common key does not decrypt this WAD")
        new = u8_replace(plain, CA_PATH, lzma_alone(ca_der)) if plain[:4] == b"\x55\xaa\x38\x2d" else None
        if new is not None:
            done, plain = True, new
            struct.pack_into(">Q20s", m, rec + 8, len(plain), hashlib.sha1(plain).digest())
            enc = AES.new(tkey, AES.MODE_CBC, iv).encrypt(plain + bytes(up(len(plain), 16) - len(plain)))
        data += enc + bytes(up(len(enc)) - len(enc))
    if not done:
        sys.exit(CA_PATH + " not found: is this TV Show King 2?")

    m = fakesign(m)
    footer = wad[o : o + foot]
    out = struct.pack(">IHHIIIIII", hdr, typ, ver, cert, crl, tik, len(m), len(data), foot)
    for part in (certs, crls, ticket, m, data, footer):
        out += bytes(up(len(out)) - len(out)) + part
    return out


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("wad", help="the game's WAD")
    ap.add_argument("out", help="patched WAD to write")
    ap.add_argument("--common-key", required=True, help="16-byte Wii common key file")
    ap.add_argument(
        "--ca", required=True, help="the CA that signed this server's gold.gameloft.com certificate (PEM or DER)"
    )
    a = ap.parse_args()
    ca = open(a.ca, "rb").read()
    if ca.lstrip().startswith(b"-----"):
        ca = ssl.PEM_cert_to_DER_cert(ca.decode())
    out = patch(open(a.wad, "rb").read(), open(a.common_key, "rb").read(), ca)
    open(a.out, "wb").write(out)
    print("wrote", a.out)


if __name__ == "__main__":
    main()
