#!/usr/bin/env python3
"""Dump game code from the MarioCube rclone remotes for WFC research.

DS / DSi / DSiWare: ARM9 (BLZ-decompressed), every ARM9 overlay (decompressed) and ARM9i.
Wii: main.dol, every .dol/.rel/.rso/.sel/.elf (Yaz0-decompressed), RELs inside rel archives,
opening.bnr and fst.txt (Korean discs need --korean-key).
WiiWare, Virtual Console, channels and all other WADs ("wad"): a folder per WAD with the decrypted
00000000.app banner, the boot content, every other content that is code, the code files and RELs inside
U8 contents (<content>.app__<name>) and any content holding a Message Board letterform.

The remotes are served over local HTTP (`rclone serve http`) and read with Range requests, so only
the needed byte ranges are fetched, never whole images. Re-running skips finished games.

  python3 tools/wfc_dump.py /Volumes/SSD/larsen/wfc-research --common-key common-key.bin
"""

import argparse
import hashlib
import io
import os
import re
import shutil
import signal
import socket
import struct
import subprocess
import time
import traceback
import urllib.parse
import urllib.request
import zipfile
from concurrent.futures import ThreadPoolExecutor

from Crypto.Cipher import AES

WADS = "Nintendo - Wii/No-Intro/Digital (WAD)"
SOURCES = {  # kind: (remote, folder, regex the file path must match)
    "ds": ("mcubeds", "Nintendo - Nintendo DS/No-Intro/Cartridges (Decrypted)", r"\.zip$"),
    "dsi": ("mcubeds", "Nintendo - Nintendo DSi/No-Intro/Cartridges (Decrypted)", r"\.zip$"),
    "dsiware": ("mcubeds", "Nintendo - Nintendo DSi/No-Intro/Digital (CDN) (Decrypted)", r"\.zip$"),
    "wii": ("mcubewii", "Nintendo - Wii/Redump/[WBFS]", r"\.wbfs$"),
    "wiiware": ("mcubewii", WADS, r"\(WiiWare\)\.zip$"),
    "vc": ("mcubewii", WADS, r"\(Virtual Console\)\.zip$"),
    "channel": ("mcubewii", WADS, r"\(Channel[^)]*\)( \([^)]*\))*\.zip$"),  # also "(Channel, Shortcut)", "(Alt)"
    "wad": ("mcubewii", WADS, r"\.zip$"),  # everything the kinds above don't take: System, DLC, Update, ...
}
WAD_KINDS = {"wiiware", "vc", "channel", "wad"}
RCLONE = ["--read-only", "--dir-cache-time", "1000h", "--tpslimit", "8", "--vfs-cache-mode", "off"]


class HttpFile(io.RawIOBase):
    """Seekable read-only file over HTTP Range requests."""

    def __init__(self, url):
        self.url, self.pos = url, 0
        req = urllib.request.Request(url, method="HEAD")
        with urllib.request.urlopen(req, timeout=120) as r:
            self.size = int(r.headers["Content-Length"])

    def readable(self):
        return True

    def seekable(self):
        return True

    def tell(self):
        return self.pos

    def seek(self, off, whence=0):
        self.pos = [off, self.pos + off, self.size + off][whence]
        return self.pos

    def readinto(self, b):
        n = min(len(b), self.size - self.pos)
        if n <= 0:
            return 0
        for attempt in range(5):
            try:
                req = urllib.request.Request(self.url, headers={"Range": f"bytes={self.pos}-{self.pos + n - 1}"})
                with urllib.request.urlopen(req, timeout=120) as r:
                    data = r.read()
                break
            except OSError:
                if attempt == 4:
                    raise
                time.sleep(2**attempt * 5)
        b[: len(data)] = data
        self.pos += len(data)
        return len(data)


def open_remote(base, rel, buf=4 << 20):
    return io.BufferedReader(HttpFile(base + urllib.parse.quote(rel)), buffer_size=buf)


def serve(remote):
    """Start rclone serve http on a free port, so parallel runs don't talk to each other's server."""
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        port = s.getsockname()[1]
    p = subprocess.Popen(
        ["rclone", "serve", "http", remote + ":", "--addr", f"127.0.0.1:{port}", *RCLONE], stderr=subprocess.DEVNULL
    )
    for _ in range(60):
        if p.poll() is not None:
            raise SystemExit(f"rclone serve for {remote} exited")
        try:
            urllib.request.urlopen(f"http://127.0.0.1:{port}/", timeout=5).close()
            return p, f"http://127.0.0.1:{port}/"
        except OSError:
            time.sleep(1)
    p.kill()
    raise SystemExit(f"rclone serve for {remote} did not come up")


def listing(remote, sub, cache):
    """Recursive file list, cached so re-runs cost no Drive API quota."""
    if not os.path.exists(cache):
        out = subprocess.run(
            ["rclone", "lsf", "-R", "--files-only", "--tpslimit", "4", f"{remote}:{sub}"],
            check=True,
            capture_output=True,
            text=True,
        ).stdout
        with open(cache + ".part", "w") as f:
            f.write(out)
        os.replace(cache + ".part", cache)
    return [f"{sub}/{line}" for line in open(cache).read().splitlines() if line]


def safe(name):
    return name.replace("/", "_").replace(":", "_")


def write_atomic(dest, data):
    with open(dest + ".part", "wb") as o:
        o.write(data)
    os.replace(dest + ".part", dest)


# ---------- DS ----------


def lz_decompress(src):
    """Forward LZ77 type 0x10 (LZ10) or 0x11 (LZ11), as some games use for whole overlays
    (Clubhouse Games / 42 All-Time Classics). Returns None unless src is exactly such a stream,
    so plain code that merely starts with 0x10/0x11 is left alone."""
    if len(src) < 8 or src[0] not in (0x10, 0x11):
        return None
    t, n, i = src[0], int.from_bytes(src[1:4], "little"), 4
    if n == 0:
        n, i = int.from_bytes(src[4:8], "little"), 8
    if not len(src) < n <= len(src) * 16:
        return None
    out = bytearray()
    try:
        while len(out) < n:
            flags = src[i]
            i += 1
            for b in range(8):
                if len(out) >= n:
                    break
                if not flags & (0x80 >> b):
                    out.append(src[i])
                    i += 1
                    continue
                if t == 0x10:
                    ln, d, i = (src[i] >> 4) + 3, ((src[i] & 0xF) << 8 | src[i + 1]) + 1, i + 2
                elif src[i] >> 4 == 0:
                    ln = ((src[i] & 0xF) << 4 | src[i + 1] >> 4) + 0x11
                    d, i = ((src[i + 1] & 0xF) << 8 | src[i + 2]) + 1, i + 3
                elif src[i] >> 4 == 1:
                    ln = ((src[i] & 0xF) << 12 | src[i + 1] << 4 | src[i + 2] >> 4) + 0x111
                    d, i = ((src[i + 2] & 0xF) << 8 | src[i + 3]) + 1, i + 4
                else:
                    ln, d, i = (src[i] >> 4) + 1, ((src[i] & 0xF) << 8 | src[i + 1]) + 1, i + 2
                if d > len(out):
                    return None
                for _ in range(ln):
                    out.append(out[-d])
    except IndexError:
        return None
    return bytes(out[:n]) if len(src) - i < 32 else None  # stream must fill the file (bar padding)


def blz_decompress(data):
    """Backward-LZ (CUE BLZ) as used for ARM9 static modules."""
    hdr, inc_len = struct.unpack_from("<II", data, len(data) - 8)
    enc_len, hdr_len = hdr & 0xFFFFFF, hdr >> 24
    end = len(data)
    buf = bytearray(data) + bytearray(inc_len)
    src, dst, stop = end - hdr_len, end + inc_len, end - enc_len
    while src > stop:
        src -= 1
        flags = buf[src]
        for _ in range(8):
            if src <= stop:
                break
            if flags & 0x80:
                info = buf[src - 1] << 8 | buf[src - 2]
                src -= 2
                disp, n = (info & 0xFFF) + 3, (info >> 12) + 3
                for _ in range(n):
                    dst -= 1
                    buf[dst] = buf[dst + disp]
            else:
                src -= 1
                dst -= 1
                buf[dst] = buf[src]
            flags = (flags << 1) & 0xFF
    assert dst >= src, "BLZ stream overran itself"
    return bytes(buf)


def arm9_decompressed(arm9, ram_addr):
    i = arm9.find(b"\x21\x06\xc0\xde\xde\xc0\x06\x21")  # nitrocode BE + LE ends ModuleParams
    if i < 0x1C:
        return arm9
    comp_end = struct.unpack_from("<I", arm9, i - 0x1C + 0x14)[0]
    if not comp_end:
        return arm9
    end = comp_end - ram_addr
    return blz_decompress(arm9[:end]) + arm9[end:]


def is_srl(name):
    base = os.path.basename(name)
    return base.lower().endswith((".nds", ".dsi", ".srl")) or re.fullmatch(r"[0-9a-f]{8}", base) is not None


def game_dir(out, rel, marker=".done"):
    """Per-game output folder; returns None when it is already complete."""
    d = os.path.join(out, safe(os.path.splitext(os.path.basename(rel))[0]))
    if os.path.exists(os.path.join(d, marker)):
        return None
    os.makedirs(d, exist_ok=True)
    return d


def finish(d, marker=".done"):
    open(os.path.join(d, marker), "w").close()


def dump_ds(f, rel, out):
    """ARM9 (BLZ-decompressed), every ARM9 overlay (decompressed) and the DSi ARM9i, read in ROM order
    so the deflate stream is only consumed up to the last overlay."""
    d = game_dir(out, rel)
    if not d:
        return None
    with zipfile.ZipFile(f) as z:
        srl = next((n for n in z.namelist() if is_srl(n)), None)
        if not srl:
            return "no srl"
        with z.open(srl) as n:

            def at(off, size):
                if off < n.tell():
                    n.seek(off)
                n.read(off - n.tell())
                return n.read(size)

            hdr = at(0, 0x1000)
            code = hdr[0xC:0x10].decode("ascii", "replace")
            a9_off, _, a9_ram, a9_size = struct.unpack_from("<4I", hdr, 0x20)
            fat_off, fat_size, ovt_off, ovt_size = struct.unpack_from("<4I", hdr, 0x48)
            arm9 = at(a9_off, a9_size)
            ovt = at(ovt_off, ovt_size) if ovt_size else b""
            fat = at(fat_off, fat_size) if ovt else b""
            ovls = []
            for i in range(0, len(ovt) - 31, 32):
                oid, file_id, flags = struct.unpack_from("<I", ovt, i)[0], *struct.unpack_from("<II", ovt, i + 24)
                start, end = struct.unpack_from("<II", fat, file_id * 8)
                ovls.append((start, end - start, oid, flags))
            for start, size, oid, flags in sorted(ovls):
                data = at(start, size)
                if flags >> 24 & 1:
                    data = blz_decompress(data)
                else:
                    data = lz_decompress(data) or data
                write_atomic(os.path.join(d, f"overlay9_{oid:04d}.bin"), data)
            if hdr[0x12] & 2:  # DSi-enhanced / DSi-exclusive: ARM9i sits after the NTR area
                i_off, _, _, i_size = struct.unpack_from("<4I", hdr, 0x1C0)
                if i_size:
                    write_atomic(os.path.join(d, "arm9i.bin"), at(i_off, i_size))
    arm9 = arm9_decompressed(arm9, a9_ram)
    write_atomic(os.path.join(d, "arm9.bin"), arm9)
    finish(d)
    return f"{code} arm9 {len(arm9)} + {len(ovls)} overlays"


# ---------- Wii disc (WBFS) ----------


class Wbfs:
    def __init__(self, parts):
        self.files = parts
        self.split = parts[0].raw.size
        h = self.raw(0, 12)
        assert h[:4] == b"WBFS", "not WBFS"
        hd_sz, self.sec_sz = 1 << h[8], 1 << h[9]
        n_secs = (143432 * 2) >> (h[9] - 15)
        info = self.raw(hd_sz, 0x100 + n_secs * 2)
        self.wlba = struct.unpack_from(f">{n_secs}H", info, 0x100)

    def raw(self, off, n):
        out = b""
        while n:
            f = self.files[off // self.split]
            f.seek(off % self.split)
            chunk = f.read(min(n, self.split - off % self.split))
            if not chunk:
                break
            out, off, n = out + chunk, off + len(chunk), n - len(chunk)
        return out

    def read(self, off, n):
        out = bytearray()
        while n:
            sec, within = divmod(off, self.sec_sz)
            take = min(n, self.sec_sz - within)
            lba = self.wlba[sec]
            out += self.raw(lba * self.sec_sz + within, take) if lba else bytes(take)
            off, n = off + take, n - take
        return bytes(out)


MIN_FREE = 3 << 30  # leave this much of the output disk free
MAX_READ = 64 << 20  # largest DOL/REL/FST we expect on a disc


def title_key(tik, ckeys, idx=None):
    """Decrypt a ticket's title key; ckeys is [retail common key, Korean common key or None].
    idx overrides the ticket's common-key index byte."""
    idx = tik[0x1F1] if idx is None else idx
    ckey = ckeys[idx] if idx < len(ckeys) else None
    if ckey is None:
        raise ValueError(f"common key #{idx} needed" + (" (pass --korean-key)" if idx == 1 else ""))
    return AES.new(ckey, AES.MODE_CBC, tik[0x1DC:0x1E4] + bytes(8)).decrypt(tik[0x1BF:0x1CF])


def partition_reader(disc, ckey):
    count, table = struct.unpack(">II", disc.read(0x40000, 8))
    for i in range(count):
        poff, ptype = struct.unpack(">II", disc.read((table << 2) + i * 8, 8))
        if ptype == 0:
            break
    else:
        raise ValueError("no data partition")
    poff <<= 2
    tkey = title_key(disc.read(poff, 0x2A4), ckey)
    data_off = poff + (struct.unpack(">I", disc.read(poff + 0x2B8, 4))[0] << 2)

    def read(off, n):
        # garbage headers (dev-signed or odd discs) otherwise ask for gigabytes of zero clusters
        if n > MAX_READ:
            raise ValueError(f"read of {n:#x} bytes at {off:#x}: bad header or wrong key")
        out = bytearray()
        while len(out) < n:
            cl, within = divmod(off + len(out), 0x7C00)
            c = disc.read(data_off + cl * 0x8000, 0x8000)
            plain = AES.new(tkey, AES.MODE_CBC, c[0x3D0:0x3E0]).decrypt(c[0x400:])
            out += plain[within : within + n - len(out)]
        return bytes(out)

    return read


def fst_files(read, off, size):
    fst = read(off, size)
    count = struct.unpack_from(">I", fst, 8)[0]
    names = fst[count * 12 :]
    ends, path = [], []
    for i in range(1, count):
        while ends and i >= ends[-1]:
            ends.pop()
            path.pop()
        t_name, f_off, f_size = struct.unpack_from(">III", fst, i * 12)
        name = names[t_name & 0xFFFFFF :].split(b"\0", 1)[0].decode("latin-1")
        if t_name >> 24:
            ends.append(f_size)
            path.append(name)
        else:
            yield "/".join(path + [name]), f_off << 2, f_size


def yaz0_decompress(src):
    """Nintendo Yaz0 (.szs), used for many RELs."""
    n, i, out = struct.unpack_from(">I", src, 4)[0], 16, bytearray()
    while len(out) < n:
        flags = src[i]
        i += 1
        for b in range(8):
            if len(out) >= n:
                break
            if flags & (0x80 >> b):
                out.append(src[i])
                i += 1
                continue
            d = ((src[i] & 0xF) << 8 | src[i + 1]) + 1
            ln = src[i] >> 4
            if ln:
                ln, i = ln + 2, i + 2
            else:
                ln, i = src[i + 2] + 0x12, i + 3
            if d > len(out):
                raise ValueError("bad Yaz0 back-reference")
            for _ in range(ln):
                out.append(out[-d])
    return bytes(out)


# code files, also when stored compressed under their own extension (StaticR.rel.szs etc.)
WII_CODE = re.compile(r"\.(rel|dol|rso|sel|elf)(\.(szs|yaz0))?$", re.I)
# archives that may hold RELs: "rel" in the name (RELS.arc, rels.arc) or inside a rels/ folder
WII_REL_ARC = re.compile(r"(rel[^/]*|(^|/)rels?/[^/]*)\.(arc|szs|carc|u8|rarc)$", re.I)
WII_DONE = ".done-wii5"
WAD_DONE = ".done-wad1"  # bumped with each new kind of file, so older dumps get a top-up pass


def is_rel(b):
    """REL module header: unlinked (next/prev 0), sane section table, version 1-3."""
    if len(b) < 0x40:
        return False
    _, nxt, prv, nsec, soff, _, _, ver = struct.unpack_from(">8I", b)
    return nxt == prv == 0 and 1 <= nsec <= 0x100 and 1 <= ver <= 3 and 0x40 <= soff <= len(b) - nsec * 8


def arc_files(b):
    """(name, data) for every file in a U8 or RARC archive (Yaz0 already removed)."""
    if b[:4] == b"\x55\xaa\x38\x2d":  # U8
        root = struct.unpack_from(">I", b, 4)[0]
        count = struct.unpack_from(">I", b, root + 8)[0]
        names = root + count * 12
        for i in range(1, count):
            t, off, size = struct.unpack_from(">III", b, root + i * 12)
            if not t >> 24:
                yield b[names + (t & 0xFFFFFF) :].split(b"\0", 1)[0].decode("latin-1"), b[off : off + size]
    elif b[:4] == b"RARC":
        data = 0x20 + struct.unpack_from(">I", b, 0x0C)[0]
        _, _, count, ents, _, strs = struct.unpack_from(">6I", b, 0x20)
        for i in range(count):
            _, _, flags, name, off, size = struct.unpack_from(">HHHHII", b, 0x20 + ents + i * 20)
            if not flags >> 8 & 2:  # not a directory
                blob = b[data + off : data + off + size]
                yield (
                    b[0x20 + strs + name :].split(b"\0", 1)[0].decode("latin-1"),
                    yaz0_decompress(blob) if blob[:4] == b"Yaz0" else blob,
                )


def dump_wii(parts, rel, out, ckey):
    """main.dol plus every .dol/.rel/.rso/.sel in the data partition (network code often lives in RELs),
    Yaz0-decompressed. Files already on disk are not fetched again; fst.txt lists the whole disc."""
    d = game_dir(out, rel, WII_DONE)
    if not d:
        return None
    disc = Wbfs(parts)
    gid = disc.read(0, 6).decode("ascii", "replace")
    read = partition_reader(disc, ckey)
    dol_off, fst_off, fst_size = (x << 2 for x in struct.unpack(">III", read(0x420, 12)))
    if not os.path.exists(os.path.join(d, "main.dol")):
        h = read(dol_off, 0x100)
        offs, sizes = struct.unpack_from(">18I", h, 0), struct.unpack_from(">18I", h, 0x90)
        write_atomic(os.path.join(d, "main.dol"), read(dol_off, max(o + s for o, s in zip(offs, sizes) if s)))
    files = list(fst_files(read, fst_off, fst_size))
    write_atomic(os.path.join(d, "fst.txt"), "".join(f"{s}\t{p}\n" for p, _, s in files).encode())
    n = 0
    for path, off, size in files:
        m = WII_CODE.search(path)
        if m:
            dest = os.path.join(d, safe(path[: m.end(1)]))  # foo.rel.szs is saved as foo.rel
            if not os.path.exists(dest):
                data = read(off, size)
                data = yaz0_decompress(data) if data[:4] == b"Yaz0" else data
                if m.group(1).lower() == "elf" and data[:4] != b"\x7fELF":
                    continue
                write_atomic(dest, data)
            n += 1
        elif path.lower() == "opening.bnr":  # disc banner (IMET + U8), kept for research
            dest = os.path.join(d, "opening.bnr")
            if not os.path.exists(dest):
                write_atomic(dest, read(off, size))
        elif WII_REL_ARC.search(path):
            data = read(off, size)
            data = yaz0_decompress(data) if data[:4] == b"Yaz0" else data
            for name, blob in arc_files(data):
                if name.lower().endswith(".rel") and is_rel(blob):  # only real RELs out of archives
                    write_atomic(os.path.join(d, safe(f"{path}__{name}")), blob)
                    n += 1
    finish(d, WII_DONE)
    return f"{gid} main.dol + {n} code files"


# ---------- WADs (WiiWare, Virtual Console, channels) ----------


def wad_contents(data, ckeys):
    """(content index, content id, decrypted content) for every content in a WAD, boot content first."""
    hdr, _, _, cert, _, tik, tmd = struct.unpack_from(">IHHIIII", data, 0)
    up = lambda x: (x + 0x3F) & ~0x3F
    tik_off = up(hdr) + up(cert)
    tmd_off = tik_off + up(tik)
    t, m = data[tik_off : tik_off + tik], data[tmd_off : tmd_off + tmd]
    recs = [struct.unpack_from(">IHHQ20s", m, 0x1E4 + i * 36) for i in range(struct.unpack_from(">H", m, 0x1DE)[0])]
    if not recs:
        return
    start = tmd_off + up(tmd)

    def dec(tkey, idx, pos, size):
        enc = data[pos : pos + ((size + 15) & ~15)]
        return AES.new(tkey, AES.MODE_CBC, struct.pack(">H", idx) + bytes(14)).decrypt(enc)[:size]

    # some tickets carry a junk common-key index; pick the key whose first content matches its TMD hash
    tkey = None
    for k in ([None] if t[0x1F1] < len(ckeys) and ckeys[t[0x1F1]] else []) + [
        i for i, c in enumerate(ckeys) if c and i != t[0x1F1]
    ]:
        cand = title_key(t, ckeys, k)
        _, idx, _, size, sha = recs[0]
        if hashlib.sha1(dec(cand, idx, start, size)).digest() == sha:
            tkey = cand
            break
    if tkey is None:
        raise ValueError(f"no common key decrypts this WAD (ticket key index {t[0x1F1]})")
    boot = struct.unpack_from(">H", m, 0x1E0)[0]
    pos, out = start, []
    for cid, idx, _, size, _ in recs:
        out.append((idx, cid, dec(tkey, idx, pos, size)))
        pos += up(size)
    yield from sorted(out, key=lambda c: c[0] != boot)


def unwrap(b):
    """Content as stored: plain, Yaz0, or LZ10/LZ11 with or without an "LZ77" tag."""
    if b[:4] == b"Yaz0":
        return yaz0_decompress(b)
    return lz_decompress(b[4:] if b[:4] == b"LZ77" else b) or b


def is_dol(b):
    """DOL header: text0 at 0x100 and an entry point in MEM1."""
    return len(b) > 0x100 and b[:4] == b"\0\0\1\0" and b[0xE0] in (0x80, 0x81)


def is_code(b):
    return is_dol(b) or is_rel(b) or b[:4] == b"\x7fELF"


LETTERFORM = re.compile(r"(letter|thumbnail)[^/]*_LZ\.bin$", re.I)  # Wii Message Board letter (letter_LZ.bin)


def wad_unpack(data, ckeys, d):
    """Decrypted 00000000.app (banner) and the boot content, every other content that is code, and the code
    files, RELs and Message Board letterforms inside U8 contents, into folder d. Returns a summary."""
    n, letter = 0, False
    for k, (idx, cid, c) in enumerate(wad_contents(data, ckeys)):
        app = f"{cid:08x}.app"
        u = unwrap(c)
        if k == 0 or idx == 0 or is_code(u):  # boot content (often an LZ'd DOL), banner, other code
            write_atomic(os.path.join(d, app), u if is_code(u) else c)
            n += is_code(u)
            continue
        if u[:4] != b"\x55\xaa\x38\x2d":
            continue
        keep = False
        for name, blob in arc_files(u):
            blob = unwrap(blob)
            if WII_CODE.search(name) and is_code(blob):
                write_atomic(os.path.join(d, safe(f"{app}__{name}")), blob)
                n += 1
            elif WII_REL_ARC.search(name):
                for sub, rel in arc_files(blob):
                    if is_rel(rel):
                        write_atomic(os.path.join(d, safe(f"{app}__{name}__{sub}")), rel)
                        n += 1
            elif LETTERFORM.search(name):
                keep = letter = True
        if keep:
            write_atomic(os.path.join(d, app), c)  # the archive holding the letterform, as stored
    return f"{n} code files" + (", letterform" if letter else "")


def dump_wad(f, rel, out, ckeys):
    """The WAD unpacked into <out>/<name>/ (see wad_unpack); the WAD itself is not kept."""
    d = game_dir(out, rel, WAD_DONE)
    if not d:
        return None
    with zipfile.ZipFile(f) as z:
        n = next((n for n in z.namelist() if n.lower().endswith(".wad")), None)
        if n is None:
            return "no wad"
        r = wad_unpack(z.read(n), ckeys, d)
    finish(d, WAD_DONE)
    return r


def convert_wads(root, ckeys):
    """Turn WADs copied whole by older runs into unpacked folders, then delete the WAD and its banner copy.
    Smallest first, so a nearly full disk gains room as it goes."""
    wads = [
        os.path.join(root, k, f)
        for k in WAD_KINDS
        if os.path.isdir(os.path.join(root, k))
        for f in os.listdir(os.path.join(root, k))
        if f.endswith(".wad")
    ]
    for wad in sorted(wads, key=os.path.getsize):
        d, tag = wad[:-4], os.path.relpath(wad, root)
        os.makedirs(d, exist_ok=True)
        try:
            r = wad_unpack(open(wad, "rb").read(), ckeys, d)
        except Exception as e:
            print(f"{tag}\tERROR {e!r}", flush=True)
            continue
        finish(d, WAD_DONE)
        os.remove(wad)
        if os.path.exists(d + ".00000000.app"):
            os.remove(d + ".00000000.app")
        print(f"{tag}\t{r}", flush=True)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("out", help="output root; files go in <out>/wfc_bins/<kind>/<game>/")
    ap.add_argument("--common-key", required=True, help="16-byte Wii common key file")
    ap.add_argument("--korean-key", help="16-byte Wii Korean common key file (Korean discs)")
    ap.add_argument("--only", choices=list(SOURCES), action="append")
    ap.add_argument("--limit", type=int, help="stop after N files per kind (testing)")
    ap.add_argument("--match", help="only paths containing this text (case-insensitive)")
    ap.add_argument("-j", "--jobs", type=int, default=4)
    ap.add_argument("--convert-wads", action="store_true", help="only unpack WADs saved whole by older runs")
    a = ap.parse_args()
    ckey = [open(k, "rb").read(16) if k else None for k in (a.common_key, a.korean_key)]
    root = os.path.join(a.out, "wfc_bins")
    if a.convert_wads:
        return convert_wads(root, ckey)
    os.makedirs(os.path.join(root, ".lists"), exist_ok=True)
    log = open(os.path.join(root, "dump.log"), "a")
    servers = {}

    def on_term(*_):  # `kill` must not orphan the rclone servers; writes are .part + rename, so exit now
        for p, _ in servers.values():
            p.terminate()
        os._exit(143)

    signal.signal(signal.SIGTERM, on_term)
    try:
        for kind in a.only or list(SOURCES):
            remote, sub, suffix = SOURCES[kind]
            if remote not in servers:
                servers[remote] = serve(remote)
            base = servers[remote][1]
            out = os.path.join(root, kind)
            os.makedirs(out, exist_ok=True)
            files = listing(remote, sub, os.path.join(root, ".lists", kind + ".txt"))
            # Drive can hold several files with one name; dump each name once so workers don't race
            taken = [SOURCES[k][2] for k in WAD_KINDS - {"wad"}] if kind == "wad" else []
            todo = list(
                dict.fromkeys(
                    p
                    for p in files
                    if re.search(suffix, p)
                    and not any(re.search(t, p) for t in taken)
                    and (not a.match or a.match.lower() in p.lower())
                )
            )
            if a.limit:
                todo = todo[: a.limit]
            print(f"{kind}: {len(todo)} files", flush=True)
            have = set(files)

            def job(rel, kind=kind, base=base, out=out, have=have):
                if shutil.disk_usage(out).free < MIN_FREE:  # stop cleanly before the disk fills
                    return
                try:
                    if kind == "wii":
                        names = [rel] + [n for n in (rel[:-1] + str(i) for i in range(1, 10)) if n in have]
                        r = dump_wii([open_remote(base, n) for n in names], rel, out, ckey)
                    elif kind in WAD_KINDS:
                        r = dump_wad(open_remote(base, rel), rel, out, ckey)
                    else:
                        r = dump_ds(open_remote(base, rel), rel, out)
                except Exception as e:
                    r = f"ERROR {e!r}"
                    traceback.print_exc(file=log)
                if r:
                    line = f"{kind}\t{rel}\t{r}"
                    print(line, flush=True)
                    log.write(line + "\n")
                    log.flush()

            with ThreadPoolExecutor(a.jobs) as ex:
                list(ex.map(job, todo))
    finally:
        for p, _ in servers.values():
            p.terminate()


if __name__ == "__main__":
    main()
