# YAWFC — Yet Another Wi-Fi Connection Revival

> [!IMPORTANT]
> **This server will only support games that are NOT supported by other revivals** (Wiimmfi, WiiLink WFC, DIY-Fi, etc.).
> If your game already works on an existing revival, use that revival instead. Please don't report issues here for games other revivals already support.

YAWFC is a server replacement for the late Nintendo Wi-Fi Connection, forked from [WiiLink WFC](https://github.com/WiiLink24/wfc-server).

Currently this covers the online modes of:

| Game | Platform | Online features | Status |
|---|---|---|---|
| And-Kensaku | Wii | English quiz update over DLS1: the blog quiz and "which gets more hits?" quiz with US search data ([`tools/andkensaku_dls.py`](tools/andkensaku_dls.py)) | ✅ Tested, working |
| Animal Crossing: Wild World | DS | Nintendo's letters | ✅ Tested, working |
| Blast Works: Build, Trade, Destroy | Wii | Edit-data depot (`blastworksdepot.com`, plain HTTPS from the game, not WiiConnect24) in Postgres ([`blastworks/`](blastworks/))| ⚠️ Implemented from static analysis, not tested on a console |
| Boom Blox Bash Party | Wii | Level sharing: publish, search, download, rate and report levels ([`boomblox/`](boomblox/), a Go port of geigerowl's [bbxserver](https://github.com/geigerowl/bbxserver), GPL-3.0) | ⚠️ Implemented, not tested on a console |
| Fishing Resort | Wii | Ten bonus fish unlocked over DLS1 (`dlc/RVL-S22J/`, one file name per fish; USA and Japanese discs) | ⚠️ Untested on hardware |
| Guinness World Records: The Video Game | DS, Wii | Online record boards over Sake | ✅ Tested, working (DS and Wii) |
| Jam with the Band (EU) | DS | Song sharing, search and rating (plain-HTTP Sake, a patch is needed) | ✅ Tested, working |
| Wii Music | Wii | Songs by Wii mail (WiiLink), played in the browser and mailed back: [wiimusic.quatricsoftware.com](https://wiimusic.quatricsoftware.com/), see [docs/wiimusic.md](docs/wiimusic.md) | Site tested, mail needs a WiiLink number |
| Mario vs. Donkey Kong: March of the Minis | DS | Level sharing | ✅ Tested, working |
| Mario vs. Donkey Kong: Mini-Land Mayhem! | DS | Level sharing (needs a WfcPatcher or WfcReplay patch) | ✅ Tested, working |
| Mario vs. Donkey Kong: Minis March Again! | DSiWare | Level sharing | ✅ Tested, working |
| Metal Torrent | DSiWare | Online ranking, replays | ✅ Tested, working |
| MotoHeroz | WiiWare | Online events, leaderboards and ghosts | ✅ Tested, working (only the tracks listed in `moto/events.go` are used for events; the others freeze the game) |
| Nintendo Video | 3DS | Archived episodes over SpotPass, each task rotating to its next episode every week ([`nintendovideo/`](nintendovideo/), a Go port of [quatric/nintendovideo-server](https://github.com/quatric/nintendovideo-server)) | ✅ Tested, working (USA) |
| Nintendo Zone Wireless Distribution Box | DS (retail demo card) | The card's control server `nwdsrvwdbctl.nintendo.co.jp` ([`wdbctl/`](wdbctl/)): it reports its access point, gets its beacon configuration and polls for updates, and is told there are none | ⚠️ Implemented from the card's code and a capture, not tested on a console |
| Petz: Dogz Talent Show, Hamsterz Superstars, Nursery | DS | Sake tables for the `petz09ds` game (pet status, pictures, unlock bitmask) | ⚠️ Connects, but the features that tie into the Petz website don't work yet; not confirmed to be set up right |
| Personal Trainer: Cooking | DS | The Wi-Fi popular dish ranking (web gamestats), built from the dishes players upload | ✅ Tested, working (Japanese version only, "Sekai no Gohan - Shaberu! DS Oryouri Navi"; the game has no online features in other regions) |
| Personal Trainer: Walking | DS | Online ranking and the everyone's-steps journey to Neptune (web gamestats) | ✅ Tested, working (journey totals not yet tested on a console) |
| Pokémon Mystery Dungeon: Adventure Squad | WiiWare | Game services served by [`pmdungeon/`](pmdungeon/), a Go port, built into `wwfc`, of irdkwia's [Pelipper Test](https://github.com/irdkwia/pelipper-test) (GPL-3.0) | ✅ Tested, working |
| Rabbids Channel | Wii | Through Ubisoft's Quazal Rendez-Vous ([`rv/`](rv/)) | ⚠️ Implemented, not tested on a console |
| Raving Rabbids: Travel in Time | Wii | Login only; friends and matchmaking are not done | ⚠️ Partial, not tested on a console |
| Spectrobes: Origins | Wii | Sake: dig times, battle time and screenshots (`PlayInfo`) | ✅ Tested, working |
| Style Savvy | DS | Online shop sharing over Sake | ✅ Tested, working |
| TV Show King 2 | WiiWare | Downloadable question packs (your own questions and players' submitted ones) over Gameloft's XPlayer ([`gameloft/`](gameloft/)); needs a patched WAD | ✅ Working (question packs and submitted questions) |

Games that another revival already supports are handed to that revival instead: the `gameRoutes` section of
`config.xml` maps a game code prefix to an upstream server. A NAS login for a routed game is forwarded there, and
the console's later HTTP and GameSpy traffic follows it for 30 minutes (see `config_example.xml`).

## Setup
You will need:
- PostgreSQL

1. Create a PostgreSQL database. Note the database name, username, and password.
2. Use the `schema.sql` found in the root of this repo and import it into your PostgreSQL database.
3. Copy `config_example.xml` to `config.xml` and insert all the correct data. Set `apiSecret` to a real value, or the API endpoints will refuse all requests.
4. Run `go build`. The resulting executable `wwfc` is the executable of the server.
5. For Mini-Land Mayhem, apply `seed_mlm.sql` to the database after the schema (`seed_mma.sql` for Minis March Again!).
   For its Nintendo levels and Challenge, run `tools/seed_mlm_nintendo.py` and `tools/seed_mlm_contest.py` on a save
   that has the WFC levels, apply the SQL they print, and copy the `mvdk-files/` they write next to `wwfc`.
6. axing.nintendowifi.net serves Animal Crossing: Wild World's Nintendo letters (`acww/`): a new letter starts
   on each date in `acww/schedule.go`, yearly. The letter serial is kept in `axing/state.json`; set it to the
   last serial players received when moving servers, or they will skip the next letter. New letters are
   reported as the `acww_letter` event (add it to a `<webhook>` to announce them on Discord).
7. Metal Torrent (DSiWare, `gokuidsi`) uses secure Sake over HTTPS, so players need a ROM patched with
   WfcPatcher in its default NoSSL mode. Its online ranking is the `topscore` table.
8. Rabbids Channel (Wii) also needs Ubisoft's Quazal Rendez-Vous: set `<rendezvous><host>` to this server's public
   address, open UDP 21005 and 21006, and point `rgh-wii-sbx.ubisoft.com` at it (`rv/`).
9. MotoHeroz (WiiWare) talks to its own server at `https://gs1.motoheroz.com:7003/BrServer/` (`moto/`): point that
   host here and forward TCP 7003 to the NAS HTTPS port. The game skips certificate checks, so any certificate the
   NAS has loaded works. Daily events race on the game's own tracks; scores and ghosts go in the `moto_*` tables of the server's PostgreSQL database.
   The game asks the server for each event's level (the track's own `datapack/gen/tile/map/NNNN.bin`), so extract the
   119 track levels from your copy once, `python3 tools/moto_maps.py <MotoHeroz>.wad motoheroz/maps --common-key
   common-key.bin` (about 11 MB); without them every event is an empty blue level. A
   NoSSL-patched disc speaks plain HTTP, which the HTTPS port also accepts.
10. Raving Rabbids: Travel in Time (Wii) asks `onlineconfigservice.ubi.com` (plain HTTP) for its Rendez-Vous server,
   which listens on UDP 21170 and 21171: point that host here and open those ports. Login works; its friends and
   matchmaking calls are only logged so far.
11. PMD: Adventure Squad is part of `wwfc` (`pmdungeon/`): point `*.pokewii.net` here. It keeps its tables in the
    `pmdungeon` schema of the server's database and creates them on first start; `<pmdungeon>` in `config.xml` sets the
    public address, capture directory and optional resolver (see [`pmdungeon/README.md`](pmdungeon/README.md)).
12. DLS1 (game update downloads) is served from `dlc/<gamecd>/`; Wii games send gamecd as `RVL-XXXX`. Games without a
   folder are passed to Billy's (InternalLoss) DLS1. For And-Kensaku's English update, run `tools/andkensaku_quiz.py`
   on the disc's `.tr2` files, then `tools/andkensaku_dls.py --notes tools/andkensaku_en/update_notes.txt`, and copy
   `dlc/RVL-RK3J/` next to `wwfc`. Wiimmfi-patched discs log in at `naswii.wiimmfi.de`, so point that host here too.
   Dragon Quest IX downloads from `wf001.wifi.square-enix.com` instead of `dls1.nintendowifi.net`; point that host here as well
   (it checks a Square Enix root CA, so the NoSSL patch is needed), and its requests are served the same way.
   The same host is the Square Enix server of the other Square Enix and LEC games, which DIY-Fi (`64.177.115.52`) runs,
   so the DNS server answers it with DIY-Fi except for a console that has just logged in to Dragon Quest IX
   (listed in `dq9.txt` beside `<dnsHintsFile>`). Spectrobes: Beyond the Portals' `btpdspublishing.com` goes to DIY-Fi too.
   Fishing Resort (USA) and Family Fishing (Japan) send gamecd `RVL-S22J` and unlock one bonus fish per file name listed in
   `dlc/RVL-S22J/` (`<Fish>_usa` on the USA disc, `<Fish>` on the Japanese discs); they never download the files themselves,
   so those are 1-byte placeholders. The Korean disc has no network code and the game was never released in Europe.
   GTI Club Supermini Festa! (`RVL-SGIJ`) only reads the list; `dlc/RVL-SGIJ/` announces `DL_JPN_00`-`DL_JPN_15` for each region
   (a guess, untested on hardware). WarioWare: D.I.Y. Showcase (`RVL-WA4E`, `RVL-WA4J`, `RVL-WA4P`) DLS1 requests go to DIY-Fi
   (`<route gamecd="WA4" upstream="64.177.115.52"/>`, so the login and its token come from DIY-Fi too; without a route, or after a restart drops it, its old address `3.22.166.69` answers) instead of Billy's server.
13. Boom Blox Bash Party (Wii) talks to `bbxserver.ea.com` (`boomblox/`): point that host here (and, behind `l4front`, forward 443
   and 32223 like bbxserver's nginx example). The game's own TLS is SSLv3 with RC4, which Go cannot serve, so the disc needs the
   NoSSL patch (WfcPatcher's default NoSSL mode, or the Fix94 NoSSL Gecko code) and, if it still refuses, a code that defeats its
   certificate check; both are listed in bbxserver's `Notes/bbxserver_connect.txt`. Levels are stored in the `boomblox_*` tables of the server's PostgreSQL database.
   Consoles are told apart by address, as EA's server did, so players behind one IP rely on their source ports being close together.
   Three players reporting a level hide it from searches.
14. TV Show King 2 (WiiWare) downloads question packs from `https://gold.gameloft.com/` (`gameloft/`): point that host here
   and forward TCP 443 to the NAS HTTPS port. The game only trusts its own root CA, so make a CA and a `gold.gameloft.com` certificate
   (SHA-1 and RSA 2048, like the game's original root):
   `openssl req -x509 -newkey rsa:2048 -sha1 -nodes -days 7300 -subj "/CN=TV Show King 2 CA" -keyout tvsk2-ca.key -out tvsk2-ca.pem`,
   `openssl req -newkey rsa:2048 -nodes -subj "/CN=gold.gameloft.com" -keyout gold.key -out gold.csr`,
   `openssl x509 -req -sha1 -in gold.csr -CA tvsk2-ca.pem -CAkey tvsk2-ca.key -CAcreateserial -days 7300 -out gold.pem`.
   Load `gold.pem`/`gold.key` as an `<extraSNICert>` for `gold.gameloft.com`, and give players a WAD patched to trust
   your CA: `python3 tools/tvshowking2_patch.py "TV Show King 2 (USA) (WiiWare).wad" patched.wad --common-key
   common-key.bin --ca tvsk2-ca.pem` (fakesigned). Packs are `tvshowking2/packs/<Category>_<LANG>_<0-9>.txt` next to
   `wwfc`, one question a line, at most 50: `id^unused^question^right answer^wrong^wrong^wrong` in UTF-8, the id a
   number. Categories are `ArtAndLitterature`, `Entertainment`, `GeneralKnowledge`, `HistoryAndGeography`, `Language`,
   `LogicAndIQ`, `Movies`, `Music`, `ScienceAndNature` and `Sports`; languages `EN`, `FR`, `DE`, `IT`, `SP`, `NL`, `JP`.
   A pack's version is its file's modification time, so consoles download a pack again after it is edited.
   Slot 9 of every category is the players' own: questions written in the game's editor are stored in the
   `tvshowking_questions` table and the newest 50 of each language and category are served there (files for slot 9
   are ignored). Ones with a word from `profanity.txt` are stored hidden; to hide another, run
   `UPDATE tvshowking_questions SET hidden = true, changed = now() AT TIME ZONE 'utc' WHERE id = ...` (the new
   `changed` makes consoles download the pack again).
15. Blast Works: Build, Trade, Destroy (Wii, `RBR*`) shares edit data through `https://blastworksdepot.com/` (`blastworks/`): the game POSTs
   `/post` (form fields `id`, `type`, `token`, `data`, `thumbnail`) and a friend downloads `/download?wii=<id>&token=<token>` from the
   link the game mails them. This is plain HTTPS made with NHTTP, so it is not a WiiConnect24 task. Point `blastworksdepot.com` at
   the server in DNS and let Caddy proxy it to the NAS port (the handler is chosen by `Host`, so nothing else is needed):
   `blastworksdepot.com { reverse_proxy 127.0.0.1:<NAS port> }`. Uploads are kept as received in the `blastworks_data` table.
   Caveat: the game hands NHTTP its own root CA (Budcat Creations' 2005 CA, expired 2015), so the certificate Caddy serves has to be
   accepted by that; a normal Let's Encrypt certificate is not known to be. This is not tested on a console. The `data` encoding and
   what the game does with `token` (it looks like the NAS auth token) are not decoded: the server stores and returns them
   verbatim, and does not check the token.
16. Mario Kart Wii Special Ghosts (`nas/specialghost.go`): Mario Kart Wii is served by Wiimmfi, and its WiiConnect24 download
   `/raceservice/maindl_<region>_<lang>.ashx` (a `distmap.bin`) has no Special Ghost list. When that download passes through here
   for a client routed to the upstream (the race host `mariokartwii.race.gs.wiimmfi.de`, whether it arrives by name or, with that
   `Host` header, at this server's address; needing `<fallbackDNS>`, resolved to this server), the list is added to it, for every
   region and language alike. Put one RKG per ghost in `specialghosts/` next to `wwfc`, named `<id>.rkg` (a non-zero number; raw or
   Yaz0/Yaz1-compressed, such as staff ghosts). That folder is the pool: in ID order it is cut into rounds of eight, and a maindl
   lists the round its competition picks (competition ID, at offset `0x28` of the distmap, modulo the number of rounds), so each
   new competition (Wiimmfi starts one around the start of the month) moves on to the next round and the last wraps to the first.
   Wiimmfi's maindl is built per request and has neither `Last-Modified` nor `ETag`, so the competition ID in the file is what says
   a new competition is out. The folder is re-read when it changes; with no folder maindl passes through untouched. Each entry carries the
   ghost's ID, finish time, Mii and course. Players see the Special Ghost icon until the ID is in their save's received list
   (rksys.dat `0x26AE0`). The game then downloads the ghost itself from Sake (`mariokartwii.sake.gs.wiimmfi.de/SakeFileServer/download.asmx`
   or `.aspx`, `fileid` = the ghost's ID). Wiimmfi has nothing under those IDs and answers with an error (the game shows error 98020,
   "Error with HTTP GAMESTATS"), so a routed client's download whose `fileid` is in the pool is answered here with the ghost
   (the RKG exactly as saved in the folder, with `Sake-File-Result: 0`; the 0x200-byte header of a Time Trial ranking ghost is
   not wanted here, the game answered 10349 with it); any other Sake download is still forwarded. The request is logged when it
   names no pool ghost, and the served one with its headers. Tested on a console: the ghosts list, download and play.
17. Nintendo Zone Wireless Distribution Box (DS retail demo card, `wdbctl/`): after its connection test the card asks
   `https://nwdsrvwdbctl.nintendo.co.jp/ds/service/*.cgi` what to do (report its access point, fetch its beacon configuration, status,
   log, channel, browser and Pokémon-beacon checks). That name still has a DNS record, but nothing answers on it, so the card sits
   on "NetWork Error". Point `nwdsrvwdbctl.nintendo.co.jp` at this server in DNS and let the NAS TLS port (the DS exploit,
   `enableHttpsExploitDS`) answer it: the handler is chosen by `Host`. The protocol was read from the card's ARM9 code; only the answers
   that mean "nothing to change" are known, so the server sends a beacon configuration with no distribution in it (the host name and
   a 60 minute interval), and the card stays up and keeps polling. The real server's content (Nintendo Zone beacons, DS Browser pages,
   Pokémon beacons) is not recreated. Untested on a console: whether the certificate of the DS exploit is accepted for this host name
   (the card carries the same SSL library and Nintendo root list as the DS games) is the first thing to check, and each request is logged
   as `WDBCTL`.

   The ghosts in use are the 64 staff ghosts (two per course) of
   [Custom Staff Ghost Miis](https://gamebanana.com/mods/365244) by SuperstarSam05 on GameBanana, under
   [CC BY-NC-ND 4.0](https://creativecommons.org/licenses/by-nc-nd/4.0/). They are not part of this repository. They are numbered
   `1001` to `1064`. `1001` to `1010` are the ten ghosts first listed to consoles (an ID must keep its ghost: a console that
   already holds a list downloads by ID, and its save marks received IDs); `1011` to `1064` are the other 54, in cup order.
   A round of eight is therefore not one cup.

## Error 60000: a save from another server
A DS game keeps its profile ID in its save and compares it with the one it gets at login; if they differ it stops with error
60000. That happens to a save that was online on Nintendo's servers or another revival before. The game never sends its own ID
(only a Wii game with the WWFC payload does), so the server cannot correct this by itself. Mario Kart Wii without the payload
does the same. The log has a warning with the profile number when a DS game or Mario Kart Wii leaves right after its login. Ask the player for the friend code the game shows, which contains the ID, or for
the profile ID in the save, and give it to the profile:

`curl -d '{"secret":"<apiSecret>","pid":1000000500,"friendcode":"0123-4567-8901"}' http://<server>/api/profile/adopt`
(or `"oldpid":123456789` instead of `"friendcode"`)

It is refused for a profile that has stored data, since its game accepts the ID it has, and for an ID another profile holds.
A friend code whose check digits don't match this game (one from Nintendo's own servers or another revival can use a
different checksum for the same ID) is still used, not refused outright; the response's `checksum_ok` says whether it
matched, so a mistyped code can be told apart from one that just checks out differently.

## Error reporting (Sentry)
Set `<sentry><dsn>` in `config.xml` (or the `WWFC_SENTRY_DSN` environment variable, which wins) to send panics and errors to
[Sentry](https://sentry.io). It is off while there is no DSN. The frontend and the backend each report on their own, tagged
`process`. Every error-level log line is also sent (turn that off with `<captureErrors>false</captureErrors>`), tagged `module`,
with IP addresses and long numbers (profile and session IDs) replaced by `<ip>` and `<n>` so a line groups into one issue, and the same
line is sent at most once every five minutes. Client addresses, headers and cookies are never attached (`SendDefaultPII` is off).
A panic in a backend server goroutine or in either `main` is sent before the process exits; panics inside HTTP handlers are caught by
`net/http` and only logged. `pmdungeon/` reports to its own project, set by `PMD_SENTRY_DSN`.

## License
AGPL-3.0, the same as the upstream WiiLink WFC server. See `LICENSE`.
`pmdungeon/` is GPL-3.0 (by irdkwia); see `pmdungeon/LICENSE`. `boomblox/` is GPL-3.0 (port of geigerowl's bbxserver); see `boomblox/LICENSE`.

## Contact

- Email: quatricsoftware@gmail.com
- Discord: https://discord.gg/GDsUqK498S

---

More open-source projects from [quatric software](https://quatricsoftware.com/).
