#!/usr/bin/env python3
"""Print SQL seeding Mini-Land Mayhem's Challenge (tblContestInfo, Sake game id 2999) from a level in a .dsv save,
and write its 1-byte stat file to mvdk-files/<fileid>. Safe to re-run; the newest record is the active challenge.

What the game does with a tblContestInfo record (reverse engineered, US Rev 2):
- It searches "region = <its region>", sorted recordid desc, max 1, for stat_fileid, submit_expiration,
  contest_expiration, map_data, rules_data and expired (overlay 0, 0x20b19xx; result case 16 at 0x20b6638).
- A challenge is shown only when map_data passes the normal level check and rules_data is non-empty. The game
  then copies map_data + rules_data back to back into a 3152-byte level, so rules_data is 1152 bytes: level
  bytes 2000-3151.
- rules_data layout: 0-323 not decoded (left zero); 324: five titles of 21 UTF-16LE chars; 534: five
  descriptions of 61 chars; 1144: five signed language ids, one per slot (1 en, 2 fr, 3 de, 4 it, 5 es, 0 ja).
  The game shows the slot matching its language, otherwise slot 0 (overlay 0, 0x20b1c74 / 0x20b1d3c).
- submit_expiration and contest_expiration are int64 seconds since 2000-01-01 (the DS RTC epoch), compared with
  the console clock; expired is a flag.
- Nintendo's own challenge levels are the "Show NN" levels; Show 01-08 keep their localized titles at map +0x78.

Usage: seed_mlm_contest.py <save.dsv> <map_name> <submit YYYY-MM-DD> <contest end YYYY-MM-DD> [description]"""

import base64, datetime, json, os, struct, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from seed_mlm_nintendo import levels, u16str  # noqa: E402

RULES = 1152
LANGS = [1, 2, 5, -1, -1]  # slot languages of the titles stored in the Show levels: en, fr, es
STAT_FILEID = 299800001
EPOCH = datetime.datetime(2000, 1, 1)


def text(s, chars):
    b = s.encode("utf-16le")[: 2 * (chars - 1)]  # keep a terminating NUL
    return b + bytes(2 * chars - len(b))


def rules(titles, description):
    r = bytearray(RULES)
    for i in range(5):
        title = titles[i] if i < len(titles) and titles[i] else titles[0]
        r[324 + 42 * i : 324 + 42 * (i + 1)] = text(title, 21)
        r[534 + 122 * i : 534 + 122 * (i + 1)] = text(description, 61)
    r[1144:1149] = struct.pack("5b", *LANGS)
    return bytes(r)


def seconds(day):
    return int((datetime.datetime.strptime(day, "%Y-%m-%d") - EPOCH).total_seconds())


def main():
    save, name, submit, end = sys.argv[1:5]
    description = sys.argv[5] if len(sys.argv) > 5 else "Build on this level and send in your best take!"
    blob = next((b for b in levels(open(save, "rb").read()) if u16str(b[0x34:0x46]) == name), None)
    assert blob, "no level named %r in the save" % name
    titles = [u16str(blob[0x78 + 42 * i : 0x78 + 42 * (i + 1)]) for i in range(5)]
    if not titles[0]:
        titles = [name]
    assert seconds(submit) <= seconds(end)
    os.makedirs("mvdk-files", exist_ok=True)
    open(os.path.join("mvdk-files", str(STAT_FILEID)), "wb").write(b"\0")
    fields = {
        "stat_fileid": {"type": 2, "value": str(STAT_FILEID)},
        "submit_expiration": {"type": 9, "value": str(seconds(submit))},
        "contest_expiration": {"type": 9, "value": str(seconds(end))},
        "map_data": {"type": 8, "value": base64.b64encode(blob).decode()},
        "rules_data": {"type": 8, "value": base64.b64encode(rules(titles, description)).decode()},
        "expired": {"type": 2, "value": "0"},
    }
    print("BEGIN;")
    print("DELETE FROM sake_records WHERE game_id = 2999 AND table_id = 'tblContestInfo' AND owner_id = 0;")
    # shortcut: one challenge for every region code 1-7, like tblRegionInfo.
    for region in range(1, 8):
        f = dict(fields, region={"type": 0, "value": str(region)})
        print(
            "INSERT INTO sake_records (game_id, table_id, owner_id, fields) VALUES (2999, 'tblContestInfo', 0, '%s');"
            % json.dumps(f, ensure_ascii=False).replace("'", "''")
        )
    print("COMMIT;")
    print("-- challenge %r: submissions until %s, ends %s" % (titles[0], submit, end), file=sys.stderr)


if __name__ == "__main__":
    main()
