#!/usr/bin/env python3
"""Patch a DS ROM's Nintendo WFC hostnames to point at a dev server (emulator testing only).

usage: patch_rom.py in.nds out.nds HOST HTTP_PORT   (e.g. 10.0.2.2 8080 for melonDS slirp -> host)

Whole NUL-terminated strings are rewritten in place (never longer than the original).
Format strings keep their original argument count: the gamename %s moves into the URL
path (http://HOST:PORT/%s/Sake...), which the server strips again.
"""

import re, sys

src, dst, host, port = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
base = f"http://{host}" if port == "80" else f"http://{host}:{port}"

# (regex over a whole C-string, replacement template; \1.. refer to groups)
rules = [
    (rb"https://nas(?:\.test|\.dev)?\.nintendowifi\.net/ac", f"{base}/ac"),
    (rb"http://conntest\.nintendowifi\.net/", f"{base}/"),
    (rb"(?:gpcm|gpsp|natneg1|natneg2)\.gs\.nintendowifi\.net", host),
    (rb"%s\.master\.gs\.nintendowifi\.net", host),
    (rb"%s\.ms%d\.gs\.nintendowifi\.net", host),
    (rb"%s\.available\.(?:gamespy\.com|gs\.nintendowifi\.net)", host),
    (rb"http://%s\.sake\.gamespy\.com/([ -~]*)", f"{base}/%s/\\1"),
    (rb"https?://%s\.(?:secure2?\.)?sake\.gs\.nintendowifi\.net/([ -~]*)", f"{base}/%s/\\1"),
    (rb"http://%s\.sake\.gs\.nintendowifi\.net/([ -~]*)", f"{base}/%s/\\1"),
]

data = bytearray(open(src, "rb").read())
total = 0
for pat, rep in rules:
    cre = re.compile(rb"(?<![\x20-\x7e])" + pat + rb"(?![\x20-\x7e])")
    for m in list(cre.finditer(bytes(data))):
        s, e = m.span()
        new = m.expand(rep.encode())
        if len(new) > e - s:
            print(f"SKIP (too long) {m.group().decode()} -> {new.decode()}")
            continue
        data[s:e] = new + b"\x00" * ((e - s) - len(new))
        total += 1
        print(f"0x{s:x}: {m.group().decode()} -> {new.decode()}")
open(dst, "wb").write(bytes(data))
print(f"{total} patches")
