"""python3 tools/test_wfc_keyscan.py"""
from wfc_keyscan import sake_names

# strings as they sit in Mario vs. Donkey Kong: Minis March Again's ARM9
strings = ["map19", "map20", "region", "ownerid", "private", "recordid", "map_name", "my_rating", "tblMapInfo",
           "high_score", "GetMyRecords", "booleanValue", "CSceneMenu", "enemy00"]
got = sake_names(strings)
assert "tblMapInfo" in got and "map_name" in got, got
# reserved fields, SDK vocabulary, C++ classes and numbered assets are not reported
assert not {"ownerid", "recordid", "GetMyRecords", "booleanValue", "CSceneMenu", "enemy00", "map19"} & set(got), got
# a tbl* name is found even far from any field list
assert "tblContestHistory" in sake_names(["a"] * 20 + ["tblContestHistory"] + ["b"] * 20)

from wfc_keyscan import name_secret_pairs  # noqa: E402

# DWC init literals side by side; camelCase identifiers, plural words and random string tables are not pairs
strs = [(0, "mariokartds"), (12, "yeJ3x8"), (100, "getSeconds"), (112, "getDay"), (200, "Sounds"), (208, "Config"),
        (300, "6FceV4ds"), (310, "fTfvFv")]
assert name_secret_pairs(strs) == {("mariokartds", "yeJ3x8")}, name_secret_pairs(strs)
# a name with two equally near secrets is ambiguous
assert name_secret_pairs([(0, "TWoodsds"), (10, "JFuryk"), (18, "VSingh")]) == set()
from wfc_keyscan import net_info  # noqa: E402

# TrackMania Wii: both gamestats clients; Mario Kart Wii's letterform; a revival host next to certificate noise
n = net_info(b"\\getpdr\\\0/web/client/get2.asp\0letter_LZ.bin\0cod5-wii.lsg.mmp3.demonware.net\0www.thawte.com\0x.info")
assert n == {"wfc": False, "gamestats": "tcp+http", "letterform": True, "dls1": False,
             "hosts": ["cod5-wii.lsg.mmp3.demonware.net"]}, n
# DLS1: the DWC_Nd download URL
assert net_info(b"https://%s/download\0")["dls1"]
print("ok")
