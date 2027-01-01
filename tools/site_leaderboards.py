#!/usr/bin/env python3
"""Write leaderboards.json for yawfc.com/leaderboards/. Run on the web host as root, once a day from cron:

    site_leaderboards.py /var/www/yawfc/leaderboards.json

Boards come from YAWFC's own database, from DIY-Fi's public leaderboard pages and, with their permission, from the
GameStats web rankings of Wiimmfi and WiiLink WFC (signed with each game's key from game_list.tsv; no console login, and
read only). A game or board with no entries is left
out. Only in-game names and scores are published: no profile IDs, friend codes or addresses, and a name that looks like an
email address, web address or phone number is hidden. The site reads the file, so visitors never query those servers.
"""

import base64
import csv
import hashlib
import html
import json
import os
import re
import struct
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from datetime import datetime, timezone

BOX = os.environ.get("WFC_CONTAINER", "wfc")
DIYFI = "https://diy-fi.net"
WIIMMFI = "http://gamestats2.gs.wiimmfi.de"
WIILINK = "http://5.161.56.11"  # the address of our WiiLink WFC <gameRoutes>
WIILINK_GAMES = ("puyopuyo20ds", "ultimateMKds")  # the routed games that have a GameStats key
AGENT = "YAWFC-leaderboards (once a day; yawfc.com)"
PAUSE = 0.5  # seconds between GameStats requests
CATEGORIES = range(4)
LIMIT = 100
PRIVATE = re.compile(r"@\S+\.|https?:|www\.|\d[\d\s().-]{8,}\d")

# slug (as in site/src/data/leaderboard-games.js), name, platform, SAKE game ID
GUINNESS = [
    ("guinness-world-records-the-video-game-ds", "Guinness World Records: The Video Game", "DS", 2051),
    ("guinness-world-records-the-video-game-wii", "Guinness World Records: The Video Game", "Wii", 2052),
]
MVDK = [
    ("mario-vs-donkey-kong-minis-march-again", "Mario vs. Donkey Kong: Minis March Again!", "DSiWare", 2448),
    ("mario-vs-donkey-kong-mini-land-mayhem", "Mario vs. Donkey Kong: Mini-Land Mayhem!", "DS", 2999),
]
MOTO = ("motoheroz", "MotoHeroz", "WiiWare")


def query(sql):
    """Run a SELECT in the wwfc database and return its rows as dicts."""
    wrapped = f"select coalesce(json_agg(q), '[]') from ({sql}) q"
    out = subprocess.run(
        ["incus", "exec", BOX, "--", "su", "postgres", "-c", "cd /tmp && psql -At -d wwfc"],
        input=wrapped.encode(),
        check=True,
        capture_output=True,
    ).stdout.decode("utf-8", "replace")
    return json.loads(out)


def field(name):
    return f"fields->'{name}'->>'value'"


def clean(text):
    text = " ".join(str(text or "").split())
    if not text:
        return "Unknown"
    return "Hidden" if PRIVATE.search(text) else text[:40]


def board(title, columns, rows):
    """rows are value lists, best first; the rank is added here and equal scores (last column) share it."""
    ranked = []
    for i, row in enumerate(rows[:LIMIT]):
        rank = ranked[-1][0] if ranked and ranked[-1][-1] == row[-1] else i + 1
        ranked.append([rank, *row])
    return {"title": title, "columns": ["Rank", *columns], "rows": ranked}


def yawfc_game(slug, name, platform, boards):
    return {
        "slug": slug,
        "name": name,
        "platform": platform,
        "service": "YAWFC",
        "serviceUrl": "https://yawfc.com/",
        "boards": [b for b in boards if b["rows"]],
    }


def guinness(game_id):
    rows = query(
        f"select ({field('GameID')})::int as event, coalesce({field('AvatarName')}, {field('OwnerName')}) as player, "
        f"({field('Score')})::bigint as score from sake_records where game_id = {game_id} and table_id = 'RecordTable' "
        "order by event, score desc, record_id"
    )
    events = {}
    for r in rows:
        events.setdefault(r["event"], []).append([clean(r["player"]), r["score"]])
    return [board(f"Record event {event + 1}", ["Player", "Score"], v) for event, v in events.items()]


def mvdk(game_id):
    level = f"{field('map_name')} as level, {field('author_name')} as author"
    rated = query(
        f"select {level}, round(({field('average_rating')})::numeric, 1)::float as rating from sake_records "
        f"where game_id = {game_id} and table_id = 'tblMapInfo' and ({field('num_ratings')})::numeric > 0 "
        f"order by rating desc, ({field('num_ratings')})::numeric desc, record_id limit {LIMIT}"
    )
    scored = query(
        f"select {level}, ({field('high_score')})::bigint as score from sake_records where game_id = {game_id} "
        f"and table_id in ('tblMapInfo', 'tblContestSubmissions') and ({field('high_score')})::numeric > 0 "
        f"order by score desc, record_id limit {LIMIT}"
    )
    return [
        board(
            "Top rated player levels",
            ["Level", "Made by", "Rating"],
            [[clean(r["level"]), clean(r["author"]), r["rating"]] for r in rated],
        ),
        board(
            "Level high scores",
            ["Level", "Made by", "High score"],
            [[clean(r["level"]), clean(r["author"]), r["score"]] for r in scored],
        ),
    ]


def moto():
    rows = query(
        "select s.eid, p.call as player, s.score from moto_scores s join moto_players p using (plid) "
        "order by s.eid desc, s.score desc, s.sid"
    )
    events = {}
    for r in rows:
        events.setdefault(r["eid"], []).append([clean(r["player"]), r["score"]])
    return [board(f"Event {eid}", ["Player", "Score"], v) for eid, v in events.items()]


def scramble(constants, body):
    """The "data" parameter of get2.asp: a checksum, then the body XORed with the game's random stream."""
    k = [int(constants[i * 8 : i * 8 + 8], 16) for i in range(4)]
    total = sum(body)
    seed = (total & 0xFFFF) * 0x10001
    out = bytearray()
    for b in body:
        seed = (seed * k[0] + k[1]) % k[2]
        out.append(b ^ ((seed >> 16) & 0xFF))
    return base64.urlsafe_b64encode(struct.pack(">I", (total ^ k[3]) & 0xFFFFFFFF) + out).decode()


def rank_request(category):
    """The body of a top ten request: player 1, every region, highest first, any age."""
    mode_data = struct.pack("<III", 1, 10, 0)
    body = struct.pack("<IIII", 0xFFFFFFFF, category, 1, len(mode_data)) + mode_data
    return struct.pack("<II", 1, len(body) + 12) + body


def parse_rows(reply):
    """The (score, player data) pairs of a get2.asp reply."""
    if len(reply) < 12:
        return []
    count = struct.unpack_from("<I", reply, 4)[0]
    rows, at = [], 12
    for _ in range(min(count, LIMIT)):
        if at + 24 > len(reply):
            break
        _, _, score, _, _, size = struct.unpack_from("<6I", reply, at)
        rows.append((score, reply[at + 24 : at + 24 + size]))
        at += 24 + size
    return rows


def decode_name(data):
    """The name at the start of a row's data, if it reads as one. Each game lays this out its own way."""
    if len(data) > 3 and data[1] == 0 and data[3] == 0:
        text = data[:40].decode("utf-16-le", "replace")
    else:
        text = data[:32].split(b"\0")[0].decode("ascii", "replace")
    text = text.split("\0")[0].split("\\")[0]  # some games append profile keys after a backslash
    if len(text) < 2 or "\ufffd" in text or not text.isprintable() or not any(c.isalpha() for c in text):
        return None
    return text


def wiimmfi_board(category, rows):
    # Names are shown only when every row of the board has one; otherwise the data is something else.
    names = [decode_name(data) for _, data in rows]
    title = f"Ranking {category + 1}, highest first"
    if all(names):
        return board(title, ["Player", "Score"], [[clean(n), score] for n, (score, _) in zip(names, rows)])
    return board(title, ["Score"], [[score] for score, _ in rows])


def wiimmfi_games():
    """name -> (title, key, constants) for the games whose rankings can be read."""
    out = subprocess.run(
        ["incus", "exec", BOX, "--", "cat", "/opt/wfc/game_list.tsv"], check=True, capture_output=True
    ).stdout.decode("utf-8", "replace")
    rows = list(csv.reader(out.splitlines(), delimiter="\t"))[1:]
    return {r[1]: (r[0], r[5][:20], r[5][20:]) for r in rows if len(r) > 5 and len(r[5]) == 52 and r[1] != "dwctest"}


def rankings(base, code, key, constants, categories, host=None):
    """A game's boards that have entries, and their categories, from the GameStats server at base."""
    url = f"{base}/{code}/web/client/get2.asp?pid=1"
    time.sleep(PAUSE)
    token = fetch_bytes(url, host)
    signature = hashlib.sha1(key.encode() + token).hexdigest()
    boards, found = [], []
    for category in categories:
        time.sleep(PAUSE)
        data = scramble(constants, rank_request(category))
        rows = parse_rows(fetch_bytes(f"{url}&hash={signature}&data={data}", host))
        if any(score for score, _ in rows):
            boards.append(wiimmfi_board(category, rows))
            found.append(category)
    return boards, found


def gamestats_game(service, service_url, code, title, categories, boards):
    match = re.match(r"(.*?)\s*\(([^()]*)\)\s*$", title)
    return {
        "slug": f"{service.split()[0].lower()}-{code.lower()}",
        "name": match[1] if match else title,
        "platform": match[2] if match else "Wii or DS",
        "service": service,
        "serviceUrl": service_url,
        "categories": categories,
        "boards": boards,
    }


def wiilink(old):
    """WiiLink WFC's rankings for the games routed to it. A game that fails keeps its previous boards."""
    known = {g["slug"]: g for g in old}
    table = wiimmfi_games()
    games = []
    for code in WIILINK_GAMES:
        title, key, constants = table[code]
        try:
            boards, found = rankings(WIILINK, code, key, constants, CATEGORIES, "gamestats.gs.nintendowifi.net")
        except OSError as e:
            print(f"WiiLink {code}: {e}", file=sys.stderr)
            games += [g for slug, g in known.items() if slug == f"wiilink-{code.lower()}"]
            continue
        if boards:
            games.append(gamestats_game("WiiLink WFC", "https://wfc.wiilink.ca/", code, title, found, boards))
    return games


def wiimmfi(old):
    """Wiimmfi's rankings. Every game and category is tried on Sundays (and the first time); other days only the
    ones that had entries."""
    known = {g["slug"]: g for g in old}
    everything = not old or datetime.now(timezone.utc).weekday() == 6
    games, failed_in_a_row = [], 0
    for code, (title, key, constants) in wiimmfi_games().items():
        slug = f"wiimmfi-{code.lower()}"
        before = known.get(slug)
        if not everything and not before:
            continue
        categories = CATEGORIES if everything else before["categories"]
        try:
            boards, found = rankings(WIIMMFI, code, key, constants, categories)
            failed_in_a_row = 0
        except OSError as e:
            failed_in_a_row += 1
            if failed_in_a_row >= 10:
                raise
            print(f"Wiimmfi {code}: {e}", file=sys.stderr)
            if before:
                games.append(before)
            continue
        if boards:
            games.append(gamestats_game("Wiimmfi", "https://wiimmfi.de/", code, title, found, boards))
    return games


def fetch_bytes(url, host=None):
    headers = {"User-Agent": AGENT}
    if host:
        headers["Host"] = host
    req = urllib.request.Request(url, headers=headers)
    with urllib.request.urlopen(req, timeout=30) as r:
        return r.read()


def fetch(path):
    return fetch_bytes(DIYFI + path).decode("utf-8", "replace")


def plain(fragment):
    return " ".join(html.unescape(re.sub(r"<[^>]+>", " ", fragment)).split())


def diyfi():
    """DIY-Fi's games that have entries: one request for the list, then one per such game."""
    games = []
    cards = re.findall(r'href="/leaderboards/(\w+)">(.*?)</a>', fetch("/leaderboards"), re.S)
    for code, card in cards:
        title = re.search(r"<h2>(.*?)</h2>", card, re.S)
        if "No entries" in card or not title:
            continue
        page = fetch(f"/leaderboards/{code}")
        boards = []
        for heading, table in re.findall(
            r"<h[23][^>]*>(.*?)</h[23]>(?:(?!<h[23]).)*?<table[^>]*>(.*?)</table>", page, re.S
        ):
            rows = [
                re.findall(r"<t[hd][^>]*>(.*?)</t[hd]>", tr, re.S)
                for tr in re.findall(r"<tr[^>]*>(.*?)</tr>", table, re.S)
            ]
            rows = [[clean(plain(c)) for c in row] for row in rows if row]
            if len(rows) > 1:
                boards.append({"title": plain(heading), "columns": rows[0], "rows": rows[1 : LIMIT + 1]})
        if boards:
            games.append(
                {
                    "slug": f"diyfi-{code.lower()}",
                    "name": plain(title[1]),
                    "platform": "DS",
                    "service": "DIY-Fi",
                    "serviceUrl": f"{DIYFI}/",
                    "sourceUrl": f"{DIYFI}/leaderboards/{code}",
                    "boards": boards,
                }
            )
    return games


def previous(out, service):
    try:
        with open(out) as f:
            return [g for g in json.load(f)["games"] if g["service"] == service]
    except (OSError, ValueError, KeyError):
        return []


def main(out):
    games = [yawfc_game(slug, name, platform, guinness(gid)) for slug, name, platform, gid in GUINNESS]
    games += [yawfc_game(slug, name, platform, mvdk(gid)) for slug, name, platform, gid in MVDK]
    games.append(yawfc_game(*MOTO, moto()))
    try:
        games += diyfi()
    except OSError as e:  # DIY-Fi being down keeps yesterday's boards
        print(f"DIY-Fi: {e}", file=sys.stderr)
        games += previous(out, "DIY-Fi")
    old = previous(out, "WiiLink WFC")
    try:
        games += wiilink(old)
    except (OSError, subprocess.CalledProcessError) as e:
        print(f"WiiLink: {e}", file=sys.stderr)
        games += old
    old = previous(out, "Wiimmfi")
    try:
        games += wiimmfi(old)
    except (OSError, subprocess.CalledProcessError) as e:  # likewise for Wiimmfi
        print(f"Wiimmfi: {e}", file=sys.stderr)
        games += old

    data = {
        "updated": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "games": sorted((g for g in games if g["boards"]), key=lambda g: g["name"]),
    }
    fd, tmp = tempfile.mkstemp(dir=os.path.dirname(os.path.abspath(out)), prefix="leaderboards.")
    try:
        with os.fdopen(fd, "w") as f:
            json.dump(data, f, ensure_ascii=False, separators=(",", ":"))
            f.write("\n")
        os.chmod(tmp, 0o644)
        os.replace(tmp, out)
    except Exception:
        os.unlink(tmp)
        raise


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: site_leaderboards.py OUTPUT.json")
    main(sys.argv[1])
