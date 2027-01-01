#!/usr/bin/env python3
"""Write the leaderboards page's data file: how many records YAWFC stores for each game it hosts. Run on the web host as
root, once a day from cron:

    site_leaderboards.py /var/www/yawfc/leaderboards.json

records = rows in sake_records for the game's SAKE game ID (the entries a game saves online: scores, levels, songs and
          so on).
latest  = the day of the newest of those rows (UTC), or null when the game has none.

The page reads this file and never asks the database itself, so visitors do not query the server. A game that is not in
GAMES has no entry, and the page shows a dash for it.
"""

import json
import os
import subprocess
import sys
import tempfile
from datetime import datetime, timezone

BOX = os.environ.get("WFC_CONTAINER", "wfc")

# (name and platform as in site/src/data/games.js, GameSpy gamename, SAKE game ID). The IDs are the ones the game's
# code uses (game_list.tsv lists them); Minis March Again uses the ID the level browser uses for it.
GAMES = [
    ("Guinness World Records: The Video Game", "DS", "guinnesswrds", 2051),
    ("Guinness World Records: The Video Game", "Wii", "guinnesswrwii", 2052),
    ("Jam with the Band", "DS", "bandbrosEUds", 2649),
    ("Mario vs. Donkey Kong: March of the Minis", "DS", "mmvdkds", 1374),
    ("Mario vs. Donkey Kong: Mini-Land Mayhem!", "DS", "playgroundds", 2999),
    ("Mario vs. Donkey Kong: Minis March Again!", "DSiWare", "mvsdk25ds", 2448),
]


def run(*cmd):
    return subprocess.run(["incus", "exec", BOX, "--", *cmd], check=True, capture_output=True).stdout.decode(
        "utf-8", "replace"
    )


def psql(sql):
    return run("su", "postgres", "-c", f'cd /tmp && psql -At -d wwfc -c "{sql}"')


def main(out):
    ids = ", ".join(str(game_id) for _, _, _, game_id in GAMES)
    rows = psql(
        "select game_id, count(*), to_char(max(update_time), 'YYYY-MM-DD') "
        f"from sake_records where game_id in ({ids}) group by game_id"
    )
    found = {}
    for line in rows.splitlines():
        game_id, count, latest = line.split("|")
        found[int(game_id)] = (int(count), latest or None)

    games = []
    for name, platform, gamename, game_id in GAMES:
        count, latest = found.get(game_id, (0, None))
        games.append({"name": name, "platform": platform, "gamename": gamename, "records": count, "latest": latest})

    data = {"updated": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"), "games": games}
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
