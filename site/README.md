# yawfc.com

The YAWFC website, built with Astro. The compatibility table comes from `src/data/games.js`: games YAWFC serves
itself (the table in the repository README) and games routed to other revivals (`<gameRoutes>` in the live `config.xml`).
Each game there lists its GameTDB `regions` (Europe, Japan, Korea, USA) and the `ids` (three-character ID prefixes) it uses.

The Wiimmfi games are in `src/data/wiimmfi-games.js`, which `tools/gen_site_games.py` writes from a saved copy of
https://wiimmfi.de/game and GameTDB's `wiitdb.xml` and `dstdb.xml` (https://www.gametdb.com/wiitdb.zip and `dstdb.zip`).
It drops the IDs GameTDB does not have (regions a game never came out in) and the games already in `games.js`, and
shows Wiimmfi's "Testing" as "Unconfirmed". Run it from the repository root:

    python3 tools/gen_site_games.py --wiimmfi wiimmfi.html --wiitdb wiitdb.xml --dstdb dstdb.xml

    npm install
    npm run build      # writes dist/
    npm run preview

The leaderboards page (`/leaderboards/`) reads `/leaderboards.json`, which `tools/site_leaderboards.py` writes from the
server's database once a day, so visitors never query the database. On the web host it is installed as
`/usr/local/bin/yawfc-site-leaderboards` and run by `/etc/cron.d/yawfc-site-leaderboards`:

    20 4 * * * root /usr/local/bin/yawfc-site-leaderboards /var/www/yawfc/leaderboards.json

A game is counted once it has a line in the script's `GAMES` list (its name and platform as in `src/data/games.js`, and its
SAKE game ID); the page shows a dash for the others.

Fonts are not committed (FOT-Rodin NTLG Pro is licensed). Make the subsets from your own copy:

    for w in B DB; do pyftsubset ~/Library/Fonts.old/FOT-RodinNTLGPro-$w.otf \
      --unicodes="U+0020-007E,U+00A0-00FF,U+2013,U+2014,U+2018,U+2019,U+201C,U+201D,U+2026,U+2022" \
      --flavor=woff2 --layout-features='kern,liga,palt,pwid' --output-file=public/fonts/rodin-$w.woff2; done
    pyftsubset ~/Library/Fonts.old/FOT-RodinNTLGPro-EB.otf --text=YAWFC \
      --unicodes="U+0020,U+0025,U+002B-002E,U+0030-0039" --flavor=woff2 \
      --layout-features='kern,palt' --output-file=public/fonts/rodin-EB.woff2

The EB weight sets the YAWFC wordmark and the big numbers in "YAWFC in numbers", so it needs the digits and the separators
`Intl.NumberFormat` writes (a subset without them silently falls back to the system font).

Deploy: copy `dist/` over `/var/www/yawfc` on the web server (do not delete what is there, the fonts live only on the server); Caddy
serves it at yawfc.com. The launch countdown was removed after the 11:00 AM CST launch on Saturday 19 December 2026; there is no gate now.
