#!/usr/bin/env python3
"""Write leaderboards.json for yawfc.com/leaderboards/. Run on the web host as root, once a day from cron:

    site_leaderboards.py /var/www/yawfc/leaderboards.json

Boards come from YAWFC's own database and from DIY-Fi's public leaderboard pages. A game or board with no entries is left
out. Only in-game names and scores are published: no profile IDs, friend codes or addresses, and a name that looks like an
email address, web address or phone number is hidden. The site reads the file, so visitors never query either server.
"""

import html
import json
import os
import re
import subprocess
import sys
import tempfile
import urllib.request
from datetime import datetime, timezone

BOX = os.environ.get("WFC_CONTAINER", "wfc")
DIYFI = "https://diy-fi.net"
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


def fetch(path):
    req = urllib.request.Request(DIYFI + path, headers={"User-Agent": "leaderboard-indexer (once a day)"})
    with urllib.request.urlopen(req, timeout=30) as r:
        return r.read().decode("utf-8", "replace")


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
