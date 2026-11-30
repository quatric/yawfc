#!/usr/bin/env python3
"""Extract the Nintendo WFC levels from a MvDK2 .dsv save into mvdk-files/<fileid> and print SQL seeding tblNintendoMap.
Layout (reverse engineered): 0x700-byte level records from 0x14000, 'User Level' (UTF-16) at +0x1c."""
import sys, json, os
d = open(sys.argv[1], "rb").read()[:262144]
MARK = "User Level".encode("utf-16le")
rows = []
off = 0x14000
while d[off+0x1c:off+0x1c+len(MARK)] == MARK:
    n = len(rows) + 1
    fid = 1000 + n
    open(os.path.join("mvdk-files", str(fid)), "wb").write(d[off:off+0x700])
    rows.append((n, fid)); off += 0x700
for n, fid in rows:
    f = {"nintendo_name": {"type": 5, "value": "Nintendo Level %d" % n},
         "mapid": {"type": 2, "value": str(n)},
         "fileid": {"type": 2, "value": str(fid)},
         "create_time": {"type": 7, "value": "2007-04-16T18:40:17.27"}}
    print("insert into sake_records(game_id,table_id,owner_id,fields) values (1374,'tblNintendoMap',0,'%s');" % json.dumps(f))
