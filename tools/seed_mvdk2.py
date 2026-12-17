#!/usr/bin/env python3
"""Extract the Nintendo WFC levels from a MvDK2 .dsv save into mvdk-files/<fileid> and print SQL seeding them.
Layout (reverse engineered): 0x700-byte save slots from 0x14000, 'User Level' (UTF-16) at +0x1c. Each slot is an
8-byte save header, then the level, then junk. The level is 60 + 4 * (u16 at level+0x34) bytes, the same size the
game uploads (overlay 1, 0x209a86c); serving the whole slot left the game stuck after the download.
The game reads tblNintendoMap (one row, map1..map8 = tblMapInfo record ids), then those tblMapInfo
rows, then downloads each level with fileid = mapid, so mapid must be the file id."""

import sys, json, os, zlib

d = open(sys.argv[1], "rb").read()[:262144]
MARK = "User Level".encode("utf-16le")
os.makedirs("mvdk-files", exist_ok=True)
ids = []
off = 0x14000
while d[off + 0x1C : off + 0x1C + len(MARK)] == MARK and len(ids) < 8:
    fid = 1001 + len(ids)
    n = int.from_bytes(d[off + 8 + 0x34 : off + 8 + 0x36], "little")
    data = d[off + 8 : off + 8 + 60 + 4 * n]
    open(os.path.join("mvdk-files", str(fid)), "wb").write(data)
    crc = zlib.crc32(data)
    f = {
        "mapid": {"type": 2, "value": str(fid)},
        "crc": {"type": 2, "value": str(crc - (1 << 32) if crc >= 1 << 31 else crc)},
        # the game shows at most 8 characters; the level's own name is UTF-16 at level+4
        "map_name": {"type": 5, "value": data[4:20].decode("utf-16le").rstrip("\0")},
        "mapid.create_time": {"type": 7, "value": "2007-04-16T18:40:17.270"},
    }
    print(
        "insert into sake_records(game_id,table_id,record_id,owner_id,fields) values (1374,'tblMapInfo',%d,0,'%s');"
        % (fid, json.dumps(f))
    )
    ids.append(fid)
    off += 0x700
nm = {"map%d" % (i + 1): {"type": 2, "value": str(ids[i] if i < len(ids) else 0)} for i in range(8)}
nm["nintendo_name"] = {"type": 5, "value": "Nintendo"}
print(
    "insert into sake_records(game_id,table_id,owner_id,fields) values (1374,'tblNintendoMap',0,'%s');" % json.dumps(nm)
)
