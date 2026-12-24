# Pokemon GTS relay

Set `<pokemonGTS><upstream>` to the server that runs the Generation IV GTS (for pkmnclassic.net: `http://gamestats2.gs.nintendowifi.net` with `<dns>178.62.43.212</dns>`), and point
`gamestats2.gs.nintendowifi.net` here. Requests under `/pokemondpds/` are then passed on to it.

Added on the way, for Platinum, HeartGold and SoulSilver:

* **Wii message registration.** `setProfile.asp` with password `0xFFFF` mails a four-digit code to
  `w<Wii number>@rc24.xyz` (the game says `@wii.com`); the next one carries the digits typed in. The upstream is never sent the Wii number.
* **Trade messages.** Every `<pollMinutes>`, `result.asp` is asked about each confirmed player with a deposit.
  A 292-byte answer means a trade, and one message is sent.

Mail goes out through the Mystery Dungeon account (`PMD_SMTP_*`, see `pmdungeon/README.md`). The data is in the
`pokemon_gts_mail` table.

`setProfile.asp` answers 8 bytes: a result (0) and, little-endian, 0 confirmed, 1 code sent, 2 could not send,
3 wrong code.

The upstream sees this server's address for every player, so agree the relaying and polling with whoever runs it.
