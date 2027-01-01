# Wii Music songs

`wiimusic/` serves wiimusic.quatricsoftware.com. Players mail videos from Wii Music to the site's Wii number. The site
keeps each one once, plays it in the browser and can mail it to another Wii.

## Setting up

1. In `config.xml`, fill in `wiimusicNumber` and `wiimusicPassword` with a WiiLink mail account used by nothing else.
   `wiimusicWebhook` is a Discord webhook told about each new song. `wiimusicAdminUser` and `wiimusicAdminPassword` turn on
   `/admin/`, where songs can be hidden.
2. Put `wiimusic-data/` beside `wwfc`. It holds the game's scores, instruments, drum patterns and cover pictures, so it isn't
   in the repository. `wiimusic/tools/build_data.py` makes it from a US disc, and `build_gift.py` makes `gift.bin`, the letter.
3. Mail is checked a minute after starting and then every hour. New mail is written to `wiimusic-data/mail/new` before it is
   read; a refused one moves to `mail/refused` for 90 days.

## The clip file

A mail has subject `C`, `X-Wii-AppId: 1-52363445-3031` (the disc ID, `R64E01`) and one attachment: Yaz1 data that unpacks
to `MCL.`, a CRC-32 and a 0xFD60-byte record. Subject `X` with command `00080100` is how the game greets a friend.

| Offset in the record | What |
| --- | --- |
| 0x00 | CRC-32 of the rest |
| 0x08 | song, 0 to 49 |
| 0x10, 0x11, 0x13 | tempo step, style, stage |
| 0x18 | when it was recorded, in console ticks |
| 0x7A4 + n * 0x28C8 | the six parts: melody, harmony, chord, bass, percussion 1 and 2 |
| 0xFC58 | the cover: six places, turns, sizes and poses, then the background and frame |
| 0xFD5C | seed for the band's name |

Each part has its Mii, the instrument and a stream of moves: when the player struck, which hand and how hard. It never says
which note. The game picks the notes from the song's score while it plays, with a random generator seeded in the clip.
`wiimusic/engine/engine.c` does the same; `engine/build.sh` compiles it to WebAssembly.

## Songs that are turned away

- Mail from any disc ID but the four retail ones. Most song mods change it.
- A clip whose song, stage, instrument, background or frame isn't in the retail game.
- A clip whose length doesn't fit the retail song. This catches mods that keep the retail disc ID.

## Privacy

Before a clip is stored, the maker's name, the birthday and the console ID are removed from every Mii in it, along with the
audience's Mii IDs. Wii numbers stay in the database and are never shown.

## Tests

`go test ./wiimusic` covers the format, privacy and pages. Set `WIIMUSIC_TEST_DSN` to an empty PostgreSQL database to test
mail, and `WIIMUSIC_SERVE`, `WIIMUSIC_DATA` and `WIIMUSIC_CLIPS` to run the site on a folder of clips.

## Covers

`scene.go` draws covers as the game does, from `wiimusic-data/models.json.gz`: its bodies, outfits, instruments, Tutes and the
five cover poses of each instrument, with materials run through their TEV stages. Build it with
`tools/build_models.py <extracted files> <main.dol> wiimusic-data` (needs wimgt and Pillow). Mii heads come from the Mii renderer
as 3D files and are lit by the game's own light spheres. Raise `artVersion` in `site.go` when covers or portraits change.

A cover stores, for each part of the band: position, turn, pose, scale, and whether only the head shows. It spans 30 by 30 units
from (-30, -4).

The typeface is licensed and stays out of the repository. `tools/build_fonts.py` makes the Bold and EB files from the originals, with
the Western ellipsis and quotes as the default, and the server keeps them in `wiimusic-data/fonts`.

## Who has the game

Wii Music only offers friends that the "who has this game" service, `wus.wapp.wii.com`, says own it. wwfc answers that itself
(`wus/`) and says yes for everyone. The game asks once a day, so a friend added after that day's check can't be picked until the next.
