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

Fonts are not committed (FOT-Rodin NTLG Pro is licensed). Make the subsets from your own copy:

    for w in B DB; do pyftsubset ~/Library/Fonts.old/FOT-RodinNTLGPro-$w.otf \
      --unicodes="U+0020-007E,U+00A0-00FF,U+2013,U+2014,U+2018,U+2019,U+201C,U+201D,U+2026,U+2022" \
      --flavor=woff2 --layout-features='kern,liga,palt,pwid' --output-file=public/fonts/rodin-$w.woff2; done
    pyftsubset ~/Library/Fonts.old/FOT-RodinNTLGPro-EB.otf --text=YAWFC --flavor=woff2 \
      --layout-features='kern,palt' --output-file=public/fonts/rodin-EB.woff2

Deploy: copy `dist/` over `/var/www/yawfc` on the web server (do not delete what is there, the fonts live only on the server); Caddy
serves it at yawfc.com. Until the launch time (11:00 AM CST on Saturday 19 December 2026) Caddy shows a countdown instead, for this
site and for mvdk.yawfc.com and jwtb.yawfc.com: see `deploy/launch/README.md` and `docs/launch-and-backlinks.md`. The page has a countdown
of its own too (`src/data/launch.js`, `public/launch.js`), which only matters where Caddy's gate is not in front of it.
