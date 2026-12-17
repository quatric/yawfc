#!/usr/bin/env python3
"""Generate site/public/error-codes.json, the data behind yawfc.com/error.

Input
  --src  a folder holding
           wiimmfi_errors_*.json  every code from 1 to 1000000 with the entries Wiimmfi lists for it
           errors.py              a table of six-digit codes and what they mean
           errors.js              a decoder for the five-digit codes; its error list and notes are read, its code is not run

The Wiimmfi files list, for each code, the chain of entries that describe it (class, section, group, error, ...).
Roughly a third of all codes have one, and neighbouring codes almost always share the same chain. So the output is
a flat table indexed by code: `runs` holds (first code, chain id) pairs, a chain id points into `sets`, and a set
is a list of ids into `entries`. Looking a code up is one binary search over `runs`.

Output (compact JSON)
  entries  [[type, name, info], ...]      name is the pattern the entry applies to, like 5xxyy
  sets     [[entry id, ...], ...]         set 0 is "nothing listed"
  runs     [first code, set id, ...]      sorted by code; a code belongs to the last run starting at or below it
  known    {code: [{t, g?, s?}, ...]}     exact descriptions: text, group, symbol
  prefixes [[digits, group, text, symbol], ...]  five-digit codes starting with `digits`
  notes    {code or prefix: text}         extra advice for a code or for every code starting with it
"""

import argparse
import glob
import json
import os
import subprocess

# The one sentence in the notes that is a message to the people reading the original tool, not advice.
NOTE_DROP = "Let me know if this happens and I can check it ASAP."

EXTRACT_JS = r"""
const fs = require('fs');
const src = fs.readFileSync(process.argv[1], 'utf8');
const cut = src.indexOf('// ---------- EVENT LISTENERS');
const mod = new Function(src.slice(0, cut) + '\nreturn { ALL_ERRORS, NOTES };')();
const errors = mod.ALL_ERRORS.map((e) => ({ group: e.name, code: e.code, desc: e.desc, size: e.size, symbol: e.symbol }));
process.stdout.write(JSON.stringify({ errors, notes: mod.NOTES }));
"""


def load_wiimmfi(folder):
    """Returns (entries, sets, runs) from the wiimmfi_errors_*.json files."""
    entries, entry_id = [], {}
    sets, set_id = [()], {(): 0}
    table = {}
    for path in sorted(glob.glob(os.path.join(folder, "wiimmfi_errors_*.json"))):
        with open(path, encoding="utf-8") as f:
            data = json.load(f)
        for chunk in data.values():
            for item in chunk:
                if not item["found"] or not item["infolist"]:
                    continue
                ids = []
                for i in item["infolist"]:
                    key = (i["type"], i["name"], i["info"])
                    if key not in entry_id:
                        entry_id[key] = len(entries)
                        entries.append(list(key))
                    ids.append(entry_id[key])
                chain = tuple(ids)
                if chain not in set_id:
                    set_id[chain] = len(sets)
                    sets.append(chain)
                table[item["error"]] = set_id[chain]
    runs, prev = [], 0
    for code in sorted(table):
        # a code with nothing listed ends the run before it, so gaps decode as set 0
        if runs and code != last + 1 and prev != 0:
            runs += [last + 1, 0]
            prev = 0
        if table[code] != prev:
            runs += [code, table[code]]
            prev = table[code]
        last = code
    if prev != 0:
        runs += [last + 1, 0]
    return entries, [list(s) for s in sets], runs


def lookup(runs, code):
    """The set id for a code: the run that starts at or below it (used by the tests)."""
    lo, hi, found = 0, len(runs) // 2 - 1, 0
    while lo <= hi:
        mid = (lo + hi) // 2
        if runs[mid * 2] <= code:
            found = runs[mid * 2 + 1]
            lo = mid + 1
        else:
            hi = mid - 1
    return found


def load_known(folder):
    """Exact descriptions, prefix families and notes from errors.py and errors.js."""
    ns = {}
    with open(os.path.join(folder, "errors.py"), encoding="utf-8") as f:
        exec(f.read(), ns)
    known, prefixes, notes = {}, [], {}

    def add(code, item):
        known.setdefault(int(code), [])
        if item not in known[int(code)]:
            known[int(code)].append(item)

    for code, text in ns["error_codes"].items():
        add(code, {"t": text})

    out = subprocess.run(
        ["node", "-e", EXTRACT_JS, os.path.join(folder, "errors.js")], capture_output=True, text=True, check=True
    ).stdout
    js = json.loads(out)
    for e in js["errors"]:
        digits = e["code"].rstrip("-")
        if e["size"] == 5:
            item = {"t": e["desc"], "g": e["group"]}
            if e["symbol"]:
                item["s"] = e["symbol"]
            add(digits, item)
        else:
            prefixes.append([digits, e["group"], e["desc"], e["symbol"]])
    for code, text in js["notes"].items():
        text = "\n\n".join(p for p in text.split("\n\n") if p.strip() != NOTE_DROP)
        # the tool's own markup: $name$ for a variable, [NAME] for a constant
        text = text.replace("$", "").replace("[", "").replace("]", "")
        if text:
            notes[code] = text
    # a longer prefix is more specific, so list those first
    prefixes.sort(key=lambda p: -len(p[0]))
    return known, prefixes, notes


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--src", required=True, help="folder with the wiimmfi_errors_*.json files, errors.py and errors.js")
    ap.add_argument(
        "--out", default=os.path.join(os.path.dirname(__file__), "..", "site", "public", "error-codes.json")
    )
    args = ap.parse_args()

    entries, sets, runs = load_wiimmfi(args.src)
    known, prefixes, notes = load_known(args.src)
    out = {
        "entries": entries,
        "sets": sets,
        "runs": runs,
        "known": {str(k): v for k, v in sorted(known.items())},
        "prefixes": prefixes,
        "notes": notes,
    }
    with open(args.out, "w", encoding="utf-8") as f:
        json.dump(out, f, ensure_ascii=False, separators=(",", ":"))
        f.write("\n")
    covered = sum(1 for i in range(0, len(runs), 2) if runs[i + 1] != 0)
    print(
        f"{len(entries)} entries, {len(sets)} sets, {len(runs) // 2} runs, {len(known)} known codes, "
        f"{len(prefixes)} prefixes, {len(notes)} notes -> {os.path.abspath(args.out)}"
    )


if __name__ == "__main__":
    main()
