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
  notes    {code or prefix: text}         extra advice for a code or for every code starting with it (five digits or fewer)
"""

import argparse
import glob
import json
import os
import subprocess

# The one sentence in the notes that is a message to the people reading the original tool, not advice.
NOTE_DROP = "Let me know if this happens and I can check it ASAP."

# Codes from the Error Codes support page that errors.py and errors.js do not describe. They are merged in
# load_known, after the source tables, so they only fill gaps.
#   EXTRA_KNOWN     (code, group, text)            one exact code
#   EXTRA_PREFIXES  (digits, group, text)          every five-digit code starting with `digits`
#   EXTRA_NOTES     {three-digit family: text}     advice for every code in the family
EXTRA_KNOWN = [
    # AutoConnect and the access point
    (50001, "AutoConnect & NetCheck", "No access point was found during the scan."),
    (50002, "AutoConnect & NetCheck", "The wireless network interface reported a fatal error."),
    (50003, "AutoConnect & NetCheck", "None of the configured access points could be used."),
    (50004, "AutoConnect & NetCheck", "A wireless network operation failed."),
    (50200, "AutoConnect & NetCheck", "Legacy Wayport or hotspot connection error."),
    # Nintendo Wi-Fi USB Connector
    (52003, "AutoConnect & NetCheck", "Nintendo Wi-Fi USB Connector connection failure."),
    (52103, "AutoConnect & NetCheck", "Nintendo Wi-Fi USB Connector connection failure."),
    (52203, "AutoConnect & NetCheck", "Nintendo Wi-Fi USB Connector connection failure."),
    # Flipnote Studio online, HTTP responses and internal transport errors
    (340403, "Flipnote Studio", "The server or gateway refused a Flipnote Studio request."),
    (340404, "Flipnote Studio", "A requested page, Flipnote or supporting file was unavailable."),
    (340500, "Flipnote Studio", "The server hit an internal error while handling the request."),
    (340503, "Flipnote Studio", "The server or gateway reported temporary unavailability."),
    (340605, "Flipnote Studio", "Flipnote Studio reported internal transport error 5."),
    (340611, "Flipnote Studio", "Flipnote Studio reported internal transport error 11."),
    # low-level DS wireless library startup errors, written 00008 on the page: the same code as 8
    (8, "DS wireless library", "Low-level Nintendo DS wireless library startup error."),
    (9, "DS wireless library", "Low-level Nintendo DS wireless library startup error."),
    (10, "DS wireless library", "Low-level Nintendo DS wireless library startup error."),
    (706, "DS wireless library", "Low-level Nintendo DS wireless library startup error."),
    (707, "DS wireless library", "Low-level Nintendo DS wireless library startup error."),
    (708, "DS wireless library", "Low-level Nintendo DS wireless library startup error."),
    (709, "DS wireless library", "Low-level Nintendo DS wireless library startup error."),
    (710, "DS wireless library", "Low-level Nintendo DS wireless library startup error."),
    # WiiLink's own advice for six-digit codes (the WiiLink-Bot error command's notes); notes only reach five-digit codes
    (107245, "WiiLink note", "Make sure you've installed the latest patched WAD for the relevant channel."),
    (
        107304,
        "WiiLink note",
        "Try again. If it still doesn't work, it might be a problem with your internet connection.",
    ),
    (
        107305,
        "WiiLink note",
        "Try again. If it still doesn't work, it might be a problem with your internet connection.",
    ),
    (
        117410,
        "WiiLink note",
        "If you are receiving this in the News Channel, follow https://wiilink.ca/guide/update to update it.",
    ),
    (231000, "WiiLink note", "Restart the Channel or your Wii then try again."),
    (
        231401,
        "WiiLink note",
        "You are not using the patched WAD for the Everybody Votes Channel. Please follow https://wiilink.ca/guide/install.",
    ),
    (
        231409,
        "WiiLink note",
        "You are not using the patched WAD for the Everybody Votes Channel. Please follow https://wiilink.ca/guide/install.",
    ),
    (239001, "WiiLink note", "This is a server-side issue that does not affect functionality, just press OK."),
    (258302, "WiiLink note", "Follow https://wiilink.ca/guide/update to update the Check Mii Out Channel."),
    (
        260400,
        "WiiLink note",
        "If you are receiving this in the Nintendo Channel, follow https://wiilink.ca/guide/update to update it.",
    ),
]

EXTRA_PREFIXES = [
    # DSi system errors
    ("505", "DSi system", "The DSi Network Services Agreement has not been accepted."),
    ("506", "DSi system", "Wireless Communications is disabled on the DSi."),
    ("201", "DSi system", "The DSi could not connect to Nintendo Wi-Fi Connection."),
    ("202", "DSi system", "The DSi could not connect to Nintendo Wi-Fi Connection."),
    ("203", "DSi system", "The DSi could not connect to Nintendo Wi-Fi Connection."),
    ("204", "DSi system", "The DSi could not connect to Nintendo Wi-Fi Connection."),
    ("205", "DSi system", "The DSi could not connect to Nintendo Wi-Fi Connection."),
    ("206", "DSi system", "The DSi could not connect to Nintendo Wi-Fi Connection."),
    ("207", "DSi system", "The DSi could not connect to Nintendo Wi-Fi Connection."),
    ("208", "DSi system", "The DSi could not connect to Nintendo Wi-Fi Connection."),
    ("209", "DSi system", "The DSi could not connect to Nintendo Wi-Fi Connection."),
]

EXTRA_NOTES = {
    "501": "On a DSi, 050100 to 050199 means the DSi could not reach the Internet.",
    # WiiLink's advice for five-digit codes (the WiiLink-Bot error command's notes)
    "33020": "If you are receiving this in the Check Mii Out Channel, follow https://wiilink.ca/guide/update to update it.",
    "51330": "Try changing your router's settings to use 802.11 b/g/n. If that doesn't work, try the suggestions found on Nintendo's site. https://bit.ly/2OoC0c2",
    "51331": "Try changing your router's settings to use 802.11 b/g/n. If that doesn't work, try the suggestions found on Nintendo's site. https://bit.ly/2OoC0c2",
    "51332": "Try changing your router's settings to use 802.11 b/g/n. If that doesn't work, try the suggestions found on Nintendo's site. https://bit.ly/2OoC0c2",
    "52030": "Try changing your router's settings to use 802.11 b/g/n. If that doesn't work, try the suggestions found on Nintendo's site. https://bit.ly/2OoC0c2",
    "52031": "Try changing your router's settings to use 802.11 b/g/n. If that doesn't work, try the suggestions found on Nintendo's site. https://bit.ly/2OoC0c2",
    "52032": "Try changing your router's settings to use 802.11 b/g/n. If that doesn't work, try the suggestions found on Nintendo's site. https://bit.ly/2OoC0c2",
}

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
    for code, group, text in EXTRA_KNOWN:
        add(code, {"t": text, "g": group})
    for digits, group, text in EXTRA_PREFIXES:
        prefixes.append([digits, group, text, ""])
    notes.update(EXTRA_NOTES)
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
