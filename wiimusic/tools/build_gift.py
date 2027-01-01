#!/usr/bin/env python3
"""Builds the letter that thanks a player for songs added to the site: DoujinSoft's gift letter with Wii Music art.

    build_gift.py recap_mail.eml WALLPAPER LOGO OUT

recap_mail.eml is DoujinSoft's template. Its letter archive holds nine pictures
around the text, an envelope picture and a jingle; only the pictures change.
Needs Pillow.
"""

import base64, struct, sys
from PIL import Image


def unlz(d):
    size, out, p = int.from_bytes(d[1:4], "little"), bytearray(), 4
    while len(out) < size:
        flags = d[p]
        p += 1
        for bit in range(8):
            if len(out) >= size:
                break
            if flags & 0x80 >> bit:
                v = d[p] << 8 | d[p + 1]
                p += 2
                for _ in range((v >> 12) + 3):
                    out.append(out[-(v & 0xFFF) - 1])
            else:
                out.append(d[p])
                p += 1
    return out


def lz(data):
    out, seen, pos, n = bytearray([0x10]) + len(data).to_bytes(3, "little"), {}, 0, len(data)
    while pos < n:
        at, flags = len(out), 0
        out.append(0)
        for bit in range(8):
            if pos >= n:
                break
            best, dist = 0, 0
            for c in reversed(seen.get(bytes(data[pos : pos + 3]), [])[-32:]):
                if pos - c > 4096:
                    break
                k = 0
                while k < 18 and pos + k < n and data[c + k] == data[pos + k]:
                    k += 1
                if k > best and pos - c > 1:
                    best, dist = k, pos - c
            if best >= 3:
                flags |= 0x80 >> bit
                out += bytes([best - 3 << 4 | dist - 1 >> 8, dist - 1 & 255])
            else:
                best = 1
                out.append(data[pos])
            for i in range(pos, pos + best):
                seen.setdefault(bytes(data[i : i + 3]), []).append(i)
            pos += best
        out[at] = flags
    return bytes(out) + bytes(-len(out) % 32)


def files(d):
    root, _, _ = struct.unpack(">III", d[4:16])
    count = struct.unpack(">I", d[root + 8 : root + 12])[0]
    for i in range(1, count):
        a, off, size = struct.unpack(">III", d[root + 12 * i : root + 12 * i + 12])
        if not a >> 24:
            s = root + 12 * count + (a & 0xFFFFFF)
            yield d[s : d.index(b"\0", s)].decode(), off, size, root + 12 * i


def texture(im):
    """A 16-bit RGB5A3 texture file."""
    w, h, px = *im.size, im.convert("RGB").load()
    out = bytearray(
        struct.pack(">8I", 0x0020AF30, 1, 12, 0x14, 0, h << 16 | w, 5, 0x40)
        + struct.pack(">4I", 0, 0, 1, 1)
        + bytes(16)
    )
    for by in range(0, h, 4):
        for bx in range(0, w, 4):
            for y in range(4):
                for x in range(4):
                    r, g, b = px[min(bx + x, w - 1), min(by + y, h - 1)]
                    out += struct.pack(">H", 0x8000 | r >> 3 << 10 | g >> 3 << 5 | b >> 3)
    return bytes(out)


def rebuild(arc, change):
    """Repacks an archive, passing every file through change(name, data)."""
    new = bytearray(arc[: min(o for _, o, _, _ in files(arc))])
    for name, off, size, entry in files(arc):
        data = change(name, bytes(arc[off : off + size]))
        new += bytes(-len(new) % 32)
        struct.pack_into(">II", new, entry + 4, len(new), len(data))
        new += data
    return new


def main():
    eml, wall, logo, dest = sys.argv[1:]
    text = open(eml, encoding="latin1").read().replace("\r\n", "\n")
    part = (
        text.split("name=a0000009.wii\n\n", 1)[-1]
        if "name=a0000009.wii\n\n" in text
        else text.split("filename=a0000009.wii", 1)[1]
    )
    arc = bytearray(base64.b64decode(part.split("\n--", 1)[0]))

    wall, logo = Image.open(wall).convert("RGB"), Image.open(logo).convert("RGBA")
    page = Image.new("RGB", (512, 376), "white")
    page.paste(wall.crop((0, 0, 1016, 286)).resize((512, 144), Image.LANCZOS))
    plate = logo.copy()
    plate.thumbnail((250, 60))
    halo = Image.new("RGB", (plate.width + 36, plate.height + 24), "white")
    page.paste(halo, ((512 - halo.width) // 2, 48))
    page.paste(plate, ((512 - plate.width) // 2, 60), plate)
    page.paste(wall.crop((0, 0, 1280, 160)).resize((512, 64), Image.LANCZOS).transpose(Image.FLIP_TOP_BOTTOM), (0, 312))
    xs, ys = [(0, 64), (64, 448), (448, 512)], [(0, 144), (144, 312), (312, 376)]
    cells = {
        f"my_Letter_{'abcdefghi'[r * 3 + c]}.tpl": page.crop((xs[c][0], ys[r][0], xs[c][1], ys[r][1]))
        for r in range(3)
        for c in range(3)
    }
    # The Wii stretches these to fit, and the letter must not outgrow the original.
    for k in "defh":
        im = cells[f"my_Letter_{k}.tpl"]
        cells[f"my_Letter_{k}.tpl"] = im.resize((im.width // 2, im.height // 2), Image.LANCZOS)
    cells["my_LetterS_b.tpl"] = wall.crop((190, 250, 1090, 850)).resize((144, 96), Image.LANCZOS)

    def change(name, data):
        if name in cells:
            return texture(cells[name])
        return lz(rebuild(unlz(data), change)) if name.endswith("_LZ.bin") else data

    new = rebuild(arc, change)
    open(dest, "wb").write(new)
    print(len(new), "bytes")


if __name__ == "__main__":
    main()
