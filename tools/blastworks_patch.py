"""Patch Blast Works: Build, Trade, Destroy (Wii, RBR*) to reach this server: over plain HTTP, or over HTTPS with your CA.

    python3 tools/blastworks_patch.py main.dol patched.dol --http

--http turns the game's two depot URLs (https://blastworksdepot.com/post and /download?...) into http:// ones, one
character shorter, so there is no TLS and no certificate to deal with. Point blastworksdepot.com at this server's port 80.

For HTTPS instead:

The game's depot requests (https://blastworksdepot.com/post and /download) are made with NHTTP, and the game gives NHTTP
its own root CA: Budcat Creations' 2005 CA, a 937-byte DER certificate in main.dol (at 0x802ca100), whose length
(0x3a9) is loaded by two `li r5,0x3a9` in the upload and download functions. This replaces the certificate with your CA
and fixes both lengths, so the rest of the code stays untouched.

    python3 tools/blastworks_patch.py main.dol patched.dol --ca blastworks-ca.pem

Put patched.dol back into the game (a Riivolution/Gecko-free way: replace sys/main.dol of the extracted disc). Your CA
has to fit the 937 bytes the original takes: RSA 2048 with a short subject does (about 650 bytes).

Only the USA disc (RBRE) has been looked at; the script refuses any DOL whose certificate or call sites are not where
that one has them.
"""
import argparse
import ssl
import struct
import sys

CA_ADDR = 0x802CA100
CA_LEN = 0x3A9
LI_R5 = 0x38A00000  # li r5, imm
CALL_SITES = (0x80147AB0, 0x801483F8)  # NHTTPSetRootCA's length argument, upload and download
URLS = (0x802CA6BC, 0x802CA6EC)  # the upload URL and the download URL's format string


def segments(dol):
    off = struct.unpack_from(">18I", dol, 0)
    addr = struct.unpack_from(">18I", dol, 0x48)
    size = struct.unpack_from(">18I", dol, 0x90)
    return [(o, a, s) for o, a, s in zip(off, addr, size) if s]


def file_offset(dol, vaddr):
    for o, a, s in segments(dol):
        if a <= vaddr < a + s:
            return o + vaddr - a
    sys.exit(f"address {vaddr:#x} is not in this DOL")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("dol")
    ap.add_argument("out")
    ap.add_argument("--ca", help="the CA that signed this server's blastworksdepot.com certificate (PEM or DER)")
    ap.add_argument("--http", action="store_true", help="make the game use http:// for the depot instead of https://")
    args = ap.parse_args()
    if not args.ca and not args.http:
        ap.error("give --http, --ca, or both")

    dol = bytearray(open(args.dol, "rb").read())
    if args.http:
        for url in URLS:
            o = file_offset(dol, url)
            end = dol.index(0, o)
            old = bytes(dol[o:end])
            if not old.startswith(b"https://blastworksdepot.com/"):
                sys.exit(f"no depot URL at {url:#x}")
            dol[o : end] = b"http://" + old[len(b"https://") :] + b"\0"
        print("depot URLs now start with http://")
        if not args.ca:
            open(args.out, "wb").write(dol)
            return
    ca = open(args.ca, "rb").read()
    if ca.lstrip().startswith(b"-----BEGIN"):
        ca = ssl.PEM_cert_to_DER_cert(ca.decode())
    if len(ca) > CA_LEN:
        sys.exit(f"the CA is {len(ca)} bytes, the game has room for {CA_LEN}: use RSA 2048 and a short subject")

    at = file_offset(dol, CA_ADDR)
    if dol[at : at + 4] != bytes.fromhex("308203a5") or b"Budcat" not in dol[at : at + CA_LEN]:
        sys.exit("this is not the USA Blast Works main.dol (Budcat's CA is not at 0x802ca100)")
    sites = []
    for site in CALL_SITES:
        o = file_offset(dol, site)
        if struct.unpack_from(">I", dol, o)[0] != LI_R5 | CA_LEN:
            sys.exit(f"no `li r5,0x3a9` at {site:#x}")
        sites.append(o)

    dol[at : at + CA_LEN] = ca + b"\0" * (CA_LEN - len(ca))
    for o in sites:
        struct.pack_into(">I", dol, o, LI_R5 | len(ca))
    open(args.out, "wb").write(dol)
    print(f"{args.out}: root CA replaced ({len(ca)} bytes), length patched at {', '.join(f'{s:#x}' for s in CALL_SITES)}")


if __name__ == "__main__":
    main()
