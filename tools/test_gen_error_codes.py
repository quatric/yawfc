"""python3 tools/test_gen_error_codes.py"""
import json
import os
import tempfile

from gen_error_codes import load_wiimmfi, lookup


def item(code, *infos):
    return {"error": code, "found": 1 if infos else 0,
            "infolist": [{"type": t, "name": n, "info": i} for t, n, i in infos]}


CLASS = ("Class", "2xxxx", "Auth")
ERR = ("Error", "20102", "Banned")

with tempfile.TemporaryDirectory() as folder:
    chunk = {"20000-20999": [
        item(20100, CLASS), item(20101, CLASS), item(20102, CLASS, ERR),   # 20100-20101 share a chain
        item(20103),                                                       # nothing listed
        item(20105, CLASS),                                                # a gap at 20104
        item(20106, CLASS),
    ]}
    with open(os.path.join(folder, "wiimmfi_errors_0-24999.json"), "w") as f:
        json.dump(chunk, f)
    entries, sets, runs = load_wiimmfi(folder)

def chain(code):
    return [entries[i] for i in sets[lookup(runs, code)]]

assert len(entries) == 2 and len(sets) == 3          # the empty set, [CLASS], [CLASS, ERR]
assert len(runs) == 2 * 5                            # 20100, 20102, then 20103 (nothing), 20105, and the closing 20107
assert chain(20099) == []                            # before the first run
assert chain(20100) == chain(20101) == [list(CLASS)]
assert chain(20102) == [list(CLASS), list(ERR)]
assert chain(20103) == [] and chain(20104) == []
assert chain(20105) == chain(20106) == [list(CLASS)]
assert chain(20107) == [] and chain(999999) == []    # after the last run
print("ok")
