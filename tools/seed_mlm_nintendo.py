#!/usr/bin/env python3
"""Extract the Nintendo WFC levels from a Mini-Land Mayhem .dsv save into mvdk-files/<fileid> (1-byte stat files)
and print SQL seeding tblNintendoMapInfo (Sake game id 2999). Safe to re-run.

Layout (reverse engineered): 0x800-byte slots, 8-byte slot header, then the same 2000-byte map blob the game
sends as map_data on upload: map_name UTF-16 at +0x34, author_name UTF-16 at +0x46, high_score u32 at +0x20.
The US save holds all 95 levels; the EU/JP saves are subsets of the same levels with localized names.

Usage: seed_mlm_nintendo.py <save.dsv> [qdx_map.bin to self-check offsets against a real upload]"""

import base64, json, os, struct, sys

BLOB = 2000
AUTHOR = "Nintendo".encode("utf-16le")
# Record ids and stat file ids. The game lists recordid desc, so the first slot gets the highest id
# and the levels show in save order (Toad 01 first).
ID_BASE = 299900000


def u16str(b):
    return b.decode("utf-16le").split("\0")[0]


def levels(save):
    d = save[:524288]
    out, i = [], 0
    while (i := d.find(AUTHOR, i)) >= 0:
        s = i - 0x46
        if d[s : s + 2] != b"\xff\xff" and s >= 0:
            out.append(d[s : s + BLOB])
        i += 1
    return out


def fields(blob, fid):
    return {
        "map_name": {"type": 5, "value": u16str(blob[0x34:0x46])},
        "author_name": {"type": 5, "value": u16str(blob[0x46:0x58])},
        "high_score": {"type": 1, "value": str(struct.unpack_from("<I", blob, 0x20)[0] & 0xFFFF)},
        # shortcut: the meaning of time isn't decoded; use the editor timestamp at +0x5c (2009 for these levels).
        "time": {"type": 9, "value": str(struct.unpack_from("<I", blob, 0x5C)[0])},
        "region": {"type": 0, "value": "1"},
        "stat_fileid": {"type": 2, "value": str(fid)},
        "map_data": {"type": 8, "value": base64.b64encode(blob).decode()},
    }


def main():
    lv = levels(open(sys.argv[1], "rb").read())
    if len(sys.argv) > 2:  # self-check: offsets must read the real upload's name/author/score
        q = open(sys.argv[2], "rb").read()
        f = fields(q, 0)
        assert (
            len(q) == BLOB
            and f["map_name"]["value"] == "a"
            and f["author_name"]["value"] == "qdx"
            and f["high_score"]["value"] == "14920"
        ), f
    assert lv and all(len(b) == BLOB for b in lv), "no complete level slots found"
    os.makedirs("mvdk-files", exist_ok=True)
    print("BEGIN;")
    print("DELETE FROM sake_records WHERE game_id = 2999 AND table_id = 'tblNintendoMapInfo' AND owner_id = 0;")
    for n, blob in enumerate(lv, 1):
        fid = ID_BASE + len(lv) + 1 - n
        open(os.path.join("mvdk-files", str(fid)), "wb").write(b"\0")
        print(
            "INSERT INTO sake_records (game_id, table_id, record_id, owner_id, fields) VALUES (2999, 'tblNintendoMapInfo', %d, 0, '%s');"
            % (fid, json.dumps(fields(blob, fid), ensure_ascii=False).replace("'", "''"))
        )
    print("COMMIT;")
    print("-- %d levels" % len(lv), file=sys.stderr)


if __name__ == "__main__":
    main()
