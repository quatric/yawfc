# Game credentials found by static analysis

Snapshot of what `tools/wfc_dump.py` + `tools/wfc_keyscan.py` found in the main executables of the Wii, WiiWare, DS and DSiWare
dumps (December 2026). It is a research aid, not an authority: `game_list.tsv` stays the file the server reads.

* **Game name** is the GameSpy name every WFC game logs in with. **Secret key** is its 6-character GameSpy secret.
* **Game ID** is the Sake game ID. **GameStats key** is the 20-character key of the GameStats HTTP server (`get2.asp`/`put2.asp`).
* **GameStats** says how the game talks to GameStats: `tcp` (port 29920 stats server), `http`, or both.
* **Sake** `url` means the game contains a Sake storage URL; the table/field names seen in its code are listed in the Sake section.
* **DLS1** is Nintendo's download server; the login is the game code and a fixed password (16 characters in almost every game).
* A value marked `*` is not in `game_list.tsv` yet. `?` marks a loose GameStats key candidate (found, but not tied to a GameStats call).
* Candidate lists come from pattern matching the binary; several values for one game mean the scanner could not tell which one is used.

## DLS1 (download server)

Verified by disassembly (the exact login the game sends):

| Game | Platform | Game code | Password | What the game does |
|---|---|---|---|---|
| Fishing Resort (USA) / Family Fishing (Japan) | Wii | `RVL-S22J` | `PTfZrnxVDHkYKWLt` | Lists files with empty attributes. A file named `<Fish>_usa` (USA disc) or `<Fish>` (both Japanese discs) unlocks that bonus fish; the Korean disc has the table but no network code, and the game was never released in Europe; a file starting `NetRanking_` is downloaded (256 bytes, byte-sum checksum in the last 4 bytes) for the network ranking menus. Fish: `BashouKajiki`, `Mituboshi`, `Napoleon`, `ChainPike`, `Tachiuo`, `SuketouDara`, `FlyingFish`, `ShortNoseGar`, `Harisenbon`, `RockBass`. Served from `dlc/RVL-S22J/`. |
| GTI Club Supermini Festa! (USA) | Wii | `RVL-SGIJ` | `z8MDh9i7gsdTaZWb` | Only reads the file list: entries named `DL_JPN_NN` (NN = 00-15), attribute 1 `USA`, 0x66 bytes of description each. Contents are never downloaded. |
| Minna no Joushiki Ryoku TV (Japan) | Wii | `RVL-RJTJ` | `rGeJiWB5NUgzA7Ly` (retail disc has `/use_release_server.dat`); `NMLxGcQ4EKpwDrCs` without it | Downloads `Meta.dat`, `ExamPeriod.dat` and `Exam00.dat`-`Exam16.dat` (custom `HDPK` container) for Wi-Fi diagnosis/exam content and extra answer explanations. |
| And-Kensaku (Japan) | Wii | `RVL-RK3J` | `u2LWbmTFr6ANKVQt` | English quiz update, see `tools/andkensaku_dls.py`. |

Wii and WiiWare games send the game code with an `RVL-` prefix (`RVL-XXXX`), DS games send it bare.

Upstream coverage (checked live against Billy's DLS1): it has files for 260 of the 316 DS games below, and for these Wii/WiiWare codes only: `RVL-RSBJ` Brawl (8), `RVL-R2WP` PES 2009 (2), `RVL-SUXP` PES 2010 (13), `RVL-SPVX` PES 2011 (5), `RVL-S2PX` PES 2012 (11), `RVL-S3IX` PES 2013 (9) and `RVL-SJWJ` Winning Eleven Play Maker 2010 Aoki Samurai (2). Billy also mirrors WarioWare D.I.Y. Showcase (`RVL-WA4E` / `RVL-WA4J` / `RVL-WA4P`), but yawfc sends those three to DIY-Fi (`3.22.166.69`) instead, and `RVL-WPFJ` (Pokemon Mystery Dungeon WiiWare) is served by yawfc's own `pmdungeon/`. Billy has nothing for Fishing Resort, GTI Club Supermini Festa! or Minna no Joushiki Ryoku TV, which is why yawfc serves Fishing Resort from `dlc/RVL-S22J/` and a guessed list for GTI Club from `dlc/RVL-SGIJ/` (`DL_JPN_00`-`DL_JPN_15` for each region; unverified on hardware).

Found by the scanner (every game whose code contains the DLS1 client; some may include it without using it). `?` as the code means the game takes it from the disc header. **Billy** is the number of files the upstream DLS1 (`dls1.wiimmfi.de`, which yawfc forwards to) has for the game's own code (the disc's code when the login has none), checked live; `-` means none.

| Platform | Game | Code:password | Billy |
|---|---|---|---|
| ds | 100 Classic Book Collection (Europe) | `YBNP:XVDnxv7yAkfGamqj` | 13 |
| ds | 100 Classic Books (USA) | `YBNE:HWm2ywr5UCc7PKGv` | 11 |
| ds | 100 Livres Classiques (France) | `YBNF:myn8iX5sFh3N7vGp` | 11 |
| ds | Bibliothek der Klassischen Buecher (Germany) | `YBND:3XvsEY6SVmrtPFUh` | 12 |
| ds | Blazer Drive (Japan) | `CVZJ:XYwhvDFksaVKU7Nd` | 30 |
| ds | Bleach - Dark Souls (Europe) (En,Fr,De,Es,It) | `ABZP:CYfEUP7gQSb9cZxN` | - |
| ds | Bleach - Dark Souls (USA) | `ABZE:CYfEUP7gQSb9cZxN` | - |
| ds | Bleach DS 2nd - Kokui Hirameku Requiem (Japan) | `ABZJ:CYfEUP7gQSb9cZxN` | 2 |
| ds | Bokura no Taiyou - Django & Sabata (Japan) | `ALKJ:waDedLJ7WEZnT9Sv` | 2 |
| ds | Bokura no Taiyou - Django & Sabata (Japan) (Rev 1) | `ALKJ:waDedLJ7WEZnT9Sv` | 2 |
| ds | Chou Kaseki Monster Battle - Gekitotsu Galaxy (Japan) | `YV4J:nED2Gm3yJzFUie6W` | - |
| ds | Coropata (Japan) | `B8TJ:C8495iPLUAeBENtr` | 1 |
| ds | Culdcept DS (Japan) | `YKRJ:bpwvDF54QHfgeP7x` | 29 |
| ds | Custom Beat Battle - Draglade (Japan) | `AD9J:MNBtbpQLdJsP8UnC` | 2 |
| ds | Custom Beat Battle - Draglade 2 (Japan) | `CD9J:U7Edh9enCmftYcVB` | 22 |
| ds | Daigassou! Band-Brothers DX (Japan) | `?:gscxdJiVvL2qKTYQ` | 18642 |
| ds | Daigassou! Band-Brothers DX (Japan) (Rev 1) | `?:gscxdJiVvL2qKTYQ` | 18642 |
| ds | Derby Stallion DS (Japan) | `AUMJ:Pq64UXGBMFRpda7c` | - |
| ds | Dinosaur King (Europe) (En,Fr,De,Es,It) | `A6KP:4YWNiApnr3yM5khT` | 5 |
| ds | Dinosaur King (USA) | `A6KE:7DHhEcBCZA4guYaS` | 1 |
| ds | Dragon Quest IX - Hoshizora no Mamoribito (Japan) | `YDQJ:5DKazhJUeXPkfwv9` | 3 |
| ds | Dragon Quest IX - Sentinels of the Starry Skies (Europe) (En,Fr,De,Es,It) | `YDQP:bF92CETMJgdHayWu` | 2 |
| ds | Dragon Quest IX - Sentinels of the Starry Skies (USA) (En,Fr,Es) | `YDQE:jN8dBmQZyvFi3gYa` | 3 |
| ds | DS Bungaku Zenshuu (Japan) | `YBNJ:TtQDGJgUqw9MAFhn` | 63 |
| ds | Enchanted Folk and the School of Wizardry (Europe) (En,Fr,De,Es,It) | `YNNJ:tXmR4pkEwNVByguK` | 12 |
| ds | FIFA 10 (Europe) (En,Fr,De,Es,It) | `?:h9ipLCSXWQdcG7Yw` | - |
| ds | FIFA 10 (Korea) | `?:h9ipLCSXWQdcG7Yw` | - |
| ds | FIFA 11 (Europe) (En,Fr,De,Es,It) (NDSi Enhanced) | `?:QAZd7NC3gFiqD4fh` | - |
| ds | FIFA Soccer 10 (USA) (En,Fr,De,Es,It) | `?:h9ipLCSXWQdcG7Yw` | - |
| ds | FIFA Soccer 11 (USA) (En,Fr,De,Es,It) (NDSi Enhanced) | `?:QAZd7NC3gFiqD4fh` | - |
| ds | Fire Emblem - Shin Monshou no Nazo - Hikari to Kage no Eiyuu (Japan) (Rev 1) (NDSi Enhanced) | `VI2J:vKFLcJ5WrAdNh94g` | 6 |
| ds | Fossil Fighters Champions (USA) (NDSi Enhanced) | `VDEE:bTD9RhWBG7kue6KF` | 7 |
| ds | Idolm@ster, The - Dearly Stars (Japan) (NDSi Enhanced) | `VIMJ:7WX5PDbegmstQkHG` | 21 |
| ds | Inazuma Eleven (Europe) | `YEEP:3etvzZxUcG65XLHK` | 1 |
| ds | Inazuma Eleven (France) | `YEEP:3etvzZxUcG65XLHK` | 1 |
| ds | Inazuma Eleven (Germany) | `YEEP:3etvzZxUcG65XLHK` | 1 |
| ds | Inazuma Eleven (Italy) | `YEEP:3etvzZxUcG65XLHK` | 1 |
| ds | Inazuma Eleven (Japan) | `YEEJ:SbEA4WkTYgKGzw8v` | 1 |
| ds | Inazuma Eleven (Japan) (Rev 1) | `YEEJ:SbEA4WkTYgKGzw8v` | 1 |
| ds | Inazuma Eleven (Spain) | `YEEP:3etvzZxUcG65XLHK` | 1 |
| ds | Inazuma Eleven 2 - Blizzard (Europe) | `BEEP:RqhexJMbA74sZr9T` | 1 |
| ds | Inazuma Eleven 2 - Bufera di Neve (Italy) | `BEEP:RqhexJMbA74sZr9T` | 1 |
| ds | Inazuma Eleven 2 - Eissturm (Germany) | `BEEP:RqhexJMbA74sZr9T` | 1 |
| ds | Inazuma Eleven 2 - Feuersturm (Germany) | `BEEP:RqhexJMbA74sZr9T` | 1 |
| ds | Inazuma Eleven 2 - Firestorm (Europe) | `BEEP:RqhexJMbA74sZr9T` | 1 |
| ds | Inazuma Eleven 2 - Kyoui no Shinryakusha - Blizzard (Japan) | `BEEJ:U8jrFYgQmMsn3dHb` | 1 |
| ds | Inazuma Eleven 2 - Kyoui no Shinryakusha - Blizzard (Japan) (Rev 1) | `BEEJ:U8jrFYgQmMsn3dHb` | 1 |
| ds | Inazuma Eleven 2 - Kyoui no Shinryakusha - Fire (Japan) | `BEEJ:U8jrFYgQmMsn3dHb` | 1 |
| ds | Inazuma Eleven 2 - Kyoui no Shinryakusha - Fire (Japan) (Rev 1) | `BEEJ:U8jrFYgQmMsn3dHb` | 1 |
| ds | Inazuma Eleven 2 - Tempesta di Fuoco (Italy) | `BEEP:RqhexJMbA74sZr9T` | 1 |
| ds | Inazuma Eleven 2 - Tempete de Feu (France) | `BEEP:RqhexJMbA74sZr9T` | 1 |
| ds | Inazuma Eleven 2 - Tempete de Glace (France) | `BEEP:RqhexJMbA74sZr9T` | 1 |
| ds | Inazuma Eleven 2 - Tormenta de Fuego (Spain) | `BEEP:RqhexJMbA74sZr9T` | 1 |
| ds | Inazuma Eleven 2 - Ventisca Eterna (Spain) | `BEEP:RqhexJMbA74sZr9T` | 1 |
| ds | Inazuma Eleven 3 - Sekai e no Chousen!! - Bomber (Japan) | `BE8J:TD6EfyacXuSd7GRb` | 4 |
| ds | Inazuma Eleven 3 - Sekai e no Chousen!! - Spark (Japan) | `BE8J:TD6EfyacXuSd7GRb` | 4 |
| ds | Inazuma Eleven 3 - Sekai e no Chousen!! - The Ogre (Japan) | `BE8J:TD6EfyacXuSd7GRb` | 4 |
| ds | Jet Impulse (Japan) | `?:ASJFRbunmB8vdsNM` | 6 |
| ds | Kanshuu Nihon Joushiki Ryoku Kentei Kyoukai - Imasara Hito ni wa Kikenai - Otona no Joushiki Ryoku Training DS (Japan) | `AJYJ:GqXZYngjRE9V56wK` | - |
| ds | Kanshuu Nihon Joushiki Ryoku Kentei Kyoukai - Imasara Hito ni wa Kikenai - Otona no Joushiki Ryoku Training DS (Japan) (Rev 1) | `AJYJ:GqXZYngjRE9V56wK` | - |
| ds | Kodai Ouja Kyouryuu King - 7-tsu no Kakera (Japan) | `A6KJ:b89Ca7WBwHLuKQnX` | 1 |
| ds | Kousoku Card Battle - Card Hero (Japan) | `YCHJ:yVhLADqMeic2tbXZ` | 5 |
| ds | Layton Gyosuwa Isanghan Maeul (Korea) | `A5FK:4dihuR7g3w8fMJ5t` | 1 |
| ds | Layton Gyosuwa Isanghan Maeul (Korea) (Rev 1) | `A5FK:4dihuR7g3w8fMJ5t` | 1 |
| ds | Layton Kyouju to Akuma no Hako (Japan) | `YLTJ:LfT4wrgySp5m3kBa` | 2 |
| ds | Layton Kyouju to Akuma no Hako (Japan) (Rev 1) | `YLTJ:LfT4wrgySp5m3kBa` | 2 |
| ds | Layton Kyouju to Fushigi na Machi (Japan) | `A5FJ:nzTAaPQCw5dGYciF` | 2 |
| ds | Layton Kyouju to Fushigi na Machi (Japan) (Rev 1) | `A5FJ:nzTAaPQCw5dGYciF` | 2 |
| ds | Layton Kyouju to Fushigi na Machi (Japan) (Rev 2) | `A5FJ:nzTAaPQCw5dGYciF` | 2 |
| ds | Layton Kyouju to Majin no Fue (Japan) | `BLFJ:k7EAvjc2xBMWVmHa` | 2 |
| ds | Layton Kyouju to Majin no Fue (Japan) (Rev 1) | `BLFJ:k7EAvjc2xBMWVmHa` | 2 |
| ds | Layton Kyouju to Saigo no Jikan Ryokou (Japan) | `C3JJ:Rc8PKEH6VDQkBUAv` | 1 |
| ds | Layton Kyouju to Saigo no Jikan Ryokou (Japan) (Rev 1) | `C3JJ:Rc8PKEH6VDQkBUAv` | 1 |
| ds | Magician's Quest - Mysterious Times (USA) (En,Fr,Es) | `YNNJ:tXmR4pkEwNVByguK` | 12 |
| ds | Maru Goukaku - Shikaku Dasshu! Special IT Passport Shiken, Kihon Jouhou Gijutsusha Shiken, Ouyou Jouhou Gijutsusha Shiken (Japan) | `TPPJ:vr8NyXUQ7EDwPiJ6` | - |
| ds | Maru Goukaku - Shikaku Dasshu! Special Kaigo Fukushishi Shiken (Japan) | `TAAJ:MryjkeiSNQu6zYJ4` | - |
| ds | Maru Goukaku - Shikaku Dasshu! Special Shakai Fukushishi Shiken (Japan) | `TFQJ:HFjRSkP7ELrdntp3` | - |
| ds | Maru Goukaku - Shikaku Dasshu! Special Sharoushi Shiken (Japan) | `TC4J:XcxerfhZPNV74mk2` | - |
| ds | Maru Goukaku - Shikaku Dasshu! Special Takken Shiken (Japan) | `TAQJ:t8SURDYrvHm5AWbE` | - |
| ds | Medarot DS - Kabuto Ver. (Japan) | `C6OJ:P46g3rGyuBAEwZF5` | 1 |
| ds | Medarot DS - Kabuto Ver. (Japan) (Rev 1) | `C6OJ:P46g3rGyuBAEwZF5` | 1 |
| ds | Medarot DS - Kuwagata Ver. (Japan) | `C6OJ:P46g3rGyuBAEwZF5` | 1 |
| ds | Medarot DS - Kuwagata Ver. (Japan) (Rev 1) | `C6OJ:P46g3rGyuBAEwZF5` | 1 |
| ds | Monster Racers (Japan) | `CXMJ:xp38it2n6zSVjAr7` | 1 |
| ds | Monster Racers (USA) (En,Fr,Es) | `CXME:u62MRgfnhDteb8Hp` | 1 |
| ds | Namanui Collection - Girls Style (Korea) | `AZLK:6K4pUu2WVDyRLXtY` | - |
| ds | Nettou! Powerful Koushien (Japan) | `BPUJ:hMnUXGzrEVim3g7q` | - |
| ds | Ni no Kuni - Shikkoku no Madoushi (Japan) | `B2KJ:kFEapQWCMdPJmK7H` | 3 |
| ds | Nintendo Presents - Style Boutique (Europe) (En,Fr,De,Es,It) (Demo) (Kiosk) | `AZLP:cEXjgzKVtFNLwv9J` | 14 |
| ds | Nintendo Presents - Style Boutique (Europe) (En,Fr,De,Es,It) (Rev 1) | `AZLP:cEXjgzKVtFNLwv9J` | 14 |
| ds | Nintendo Presents - Style Boutique (Europe) (En,Fr,De,Es,It) (Rev 1) (Wii U Virtual Console) | `AZLP:cEXjgzKVtFNLwv9J` | 14 |
| ds | Nobunaga no Yabou DS 2 (Japan) | `CN2J:TYfPqztma6CFpx7v` | 1 |
| ds | One Piece Gigant Battle 2 - Shin Sekai (Japan) | `TGBJ:UwcNe2mrA6B7hjJt` | 5 |
| ds | One Piece Gigant Battle 2 - Shin Sekai (Japan) (Rev 1) | `TGBJ:UwcNe2mrA6B7hjJt` | 5 |
| ds | Otona no Renai Shousetsu - DS Harlequin Selection (Japan) | `BHQJ:5ytvFnebPa8AzpMT` | 2 |
| ds | Penguin no Mondai - The World (Japan) | `BO9J:YkPBfR2jZhXcgKbG` | 1 |
| ds | Picross 3D (Europe) (En,Fr,De,Es,It) | `C6PP:TxSPnVq2bsfdE5Zc` | 79 |
| ds | Picross 3D (Europe) (En,Fr,De,Es,It) (Wii U Virtual Console) | `C6PP:TxSPnVq2bsfdE5Zc` | 79 |
| ds | Picross 3D (USA) (En,Fr,Es) | `C6PE:NfAaPDYsBywumH95` | 56 |
| ds | Picross 3D (USA) (En,Fr,Es) (Wii U Virtual Console) | `C6PE:NfAaPDYsBywumH95` | 56 |
| ds | Picross DS (Europe) (En,Fr,De,Es,It) | `AXPP:MvfLuwKXhT49RkGq` | 26 |
| ds | Picross DS (Japan) | `AXPJ:9zcenWCfDKTkiZjL` | 111 |
| ds | Picross DS (Korea) | `AXPK:gGTKCjJuc5xfkPd3` | 22 |
| ds | Picross DS (USA) (En,Fr,Es) | `AXPE:QUMs4e6S5TBXiv2m` | 108 |
| ds | Pocket Monsters - Black (Japan) (NDSi Enhanced) | `IRAJ:fZrUY6SVMLp4tdmB` | 199 |
| ds | Pocket Monsters - Black (Korea) (NDSi Enhanced) | `IRAK:3F2Uh7Nve4C8LH9z` | 79 |
| ds | Pocket Monsters - Black 2 (Japan) (Rev 1) (NDSi Enhanced) | `IRAJ:fZrUY6SVMLp4tdmB` | 199 |
| ds | Pocket Monsters - Black 2 (Korea) (NDSi Enhanced) | `IRAK:3F2Uh7Nve4C8LH9z` | 79 |
| ds | Pocket Monsters - Diamond (Japan) | `ADAJ:E3npkZwqAHyGCNVb` | 1 |
| ds | Pocket Monsters - Diamond (Japan) (Rev 1) | `ADAJ:E3npkZwqAHyGCNVb` | 1 |
| ds | Pocket Monsters - Diamond (Japan) (Rev 5) | `ADAJ:E3npkZwqAHyGCNVb` | 1 |
| ds | Pocket Monsters - Diamond (Japan) (Rev 6) | `ADAJ:E3npkZwqAHyGCNVb` | 1 |
| ds | Pocket Monsters - HeartGold (Japan) | `IPGJ:RuAy8s9jLeBJ3Qcx` | 1 |
| ds | Pocket Monsters - HeartGold (Korea) | `IPGK:erjaqN4RS5AJwE9f` | 1 |
| ds | Pocket Monsters - Pearl (Japan) | `ADAJ:E3npkZwqAHyGCNVb` | 1 |
| ds | Pocket Monsters - Pearl (Japan) (Rev 1) | `ADAJ:E3npkZwqAHyGCNVb` | 1 |
| ds | Pocket Monsters - Pearl (Japan) (Rev 5) | `ADAJ:E3npkZwqAHyGCNVb` | 1 |
| ds | Pocket Monsters - Pearl (Japan) (Rev 6) | `ADAJ:E3npkZwqAHyGCNVb` | 1 |
| ds | Pocket Monsters - Platinum (Japan) | `CPUJ:KQwJTEevSUdNpPL4` | 1 |
| ds | Pocket Monsters - SoulSilver (Japan) | `IPGJ:RuAy8s9jLeBJ3Qcx` | 1 |
| ds | Pocket Monsters - SoulSilver (Korea) | `IPGK:erjaqN4RS5AJwE9f` | 1 |
| ds | Pocket Monsters - White (Japan) (NDSi Enhanced) | `IRAJ:fZrUY6SVMLp4tdmB` | 199 |
| ds | Pocket Monsters - White (Korea) (NDSi Enhanced) | `IRAK:3F2Uh7Nve4C8LH9z` | 79 |
| ds | Pocket Monsters - White 2 (Japan) (Rev 1) (NDSi Enhanced) | `IRAJ:fZrUY6SVMLp4tdmB` | 199 |
| ds | Pocket Monsters - White 2 (Korea) (NDSi Enhanced) | `IRAK:3F2Uh7Nve4C8LH9z` | 79 |
| ds | Pocket Monsters DP - Dialga (Korea) | `ADAK:FPmMDZU5y2VjLbAd` | 1 |
| ds | Pocket Monsters DP - Palkia (Korea) | `ADAK:FPmMDZU5y2VjLbAd` | 1 |
| ds | Pocket Monsters Pt - Giratina (Korea) | `CPUK:ZEj2kg5ApSnbQhuW` | 1 |
| ds | Pokemon - Black Version (USA, Europe) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Black Version 2 (USA, Europe) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Diamant-Edition (Germany) (Rev 5) | `ADAD:ZzujfnFc5NAy3Bdv` | 1 |
| ds | Pokemon - Diamond Version (Europe) (Rev 5) | `ADAE:Sx439tCkbrWyR8X2` | 1 |
| ds | Pokemon - Diamond Version (USA, Australia) (Rev 5) | `ADAE:Sx439tCkbrWyR8X2` | 1 |
| ds | Pokemon - Diamond Version + Pokemon - Pearl Version (USA) (Demo) (Kiosk) | `ADAE:6E3tTdZcA9niNVw4` | 1 |
| ds | Pokemon - Edicion Blanca (Spain) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Edicion Blanca 2 (Spain) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Edicion Diamante (Spain) (Rev 5) | `ADAS:ZzujfnFc5NAy3Bdv` | 1 |
| ds | Pokemon - Edicion Negra (Spain) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Edicion Negra 2 (Spain) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Edicion Oro HeartGold (Spain) | `IPGS:pbgF5vDieaGX9HmE` | 1 |
| ds | Pokemon - Edicion Perla (Spain) (Rev 5) | `ADAS:ZzujfnFc5NAy3Bdv` | 1 |
| ds | Pokemon - Edicion Plata SoulSilver (Spain) | `IPGS:pbgF5vDieaGX9HmE` | 1 |
| ds | Pokemon - Edicion Platino (Spain) | `CPUS:KVS8p3uyxYZkF4Nm` | 1 |
| ds | Pokemon - Goldene Edition HeartGold (Germany) | `IPGD:6E5jYWBbkZiJnReC` | 1 |
| ds | Pokemon - HeartGold Version (Europe) | `IPGE:K5WfPEw9T3cvqzHa` | 1 |
| ds | Pokemon - HeartGold Version (USA) | `IPGE:K5WfPEw9T3cvqzHa` | 1 |
| ds | Pokemon - Pearl Version (Europe) (Rev 5) | `ADAE:Sx439tCkbrWyR8X2` | 1 |
| ds | Pokemon - Pearl Version (USA) (Rev 5) | `ADAE:Sx439tCkbrWyR8X2` | 1 |
| ds | Pokemon - Perl-Edition (Germany) (Rev 5) | `ADAD:ZzujfnFc5NAy3Bdv` | 1 |
| ds | Pokemon - Platin-Edition (Germany) | `CPUD:Uy56Cte94rT8cdqK` | 1 |
| ds | Pokemon - Schwarze Edition (Germany) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Schwarze Edition 2 (Germany) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Silberne Edition SoulSilver (Germany) | `IPGD:6E5jYWBbkZiJnReC` | 1 |
| ds | Pokemon - SoulSilver Version (Europe) | `IPGE:K5WfPEw9T3cvqzHa` | 1 |
| ds | Pokemon - SoulSilver Version (USA, Australia) | `IPGE:K5WfPEw9T3cvqzHa` | 1 |
| ds | Pokemon - Version Argent SoulSilver (France) | `IPGF:89zRqKB5DPyugWEx` | 1 |
| ds | Pokemon - Version Blanche (France) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Version Blanche 2 (France) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Version Diamant (France) (Rev 5) | `ADAF:ZzujfnFc5NAy3Bdv` | 1 |
| ds | Pokemon - Version Noire (France) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Version Noire 2 (France) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Version Or HeartGold (France) | `IPGF:89zRqKB5DPyugWEx` | 1 |
| ds | Pokemon - Version Perle (France) (Rev 5) | `ADAF:ZzujfnFc5NAy3Bdv` | 1 |
| ds | Pokemon - Version Platine (France) | `CPUF:W4ZKNVsRrnzhutkc` | 1 |
| ds | Pokemon - Versione Bianca (Italy) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Versione Bianca 2 (Italy) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Versione Diamante (Italy) (Rev 5) | `ADAI:ZzujfnFc5NAy3Bdv` | 1 |
| ds | Pokemon - Versione Nera (Italy) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Versione Nera 2 (Italy) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Versione Perla (Italy) (Rev 5) | `ADAI:ZzujfnFc5NAy3Bdv` | 1 |
| ds | Pokemon - Versione Platino (Italy) | `CPUI:FDgcxEP76e5hQiAu` | 1 |
| ds | Pokemon - Weisse Edition (Germany) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - Weisse Edition 2 (Germany) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - White Version (USA, Europe) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon - White Version 2 (USA, Europe) (NDSi Enhanced) | `IRAO:WX9x7Zh6J3aBC4zQ` | 125 |
| ds | Pokemon Conquest (Europe) (NDSi Enhanced) | `VPYP:XDgPr9aWUjx8G5Vd` | 1 |
| ds | Pokemon Conquest (USA, Australia) (NDSi Enhanced) | `VPYT:FmipebADNPgqB2t5` | 2 |
| ds | Pokemon Conquest (USA, Australia) (Rev 1) (NDSi Enhanced) | `VPYT:FmipebADNPgqB2t5` | 2 |
| ds | Pokemon Fushigi no Dungeon - Toki no Tankentai (Japan) | `?:FYm6NkH74vRys59T` | 9 |
| ds | Pokemon Fushigi no Dungeon - Yami no Tankentai (Japan) | `?:FYm6NkH74vRys59T` | - |
| ds | Pokemon Mystery Dungeon - Explorers of Darkness (Europe) (En,Fr,De,Es,It) | `YFTP:VFUXYijc4Bbg8mQJ` | 51 |
| ds | Pokemon Mystery Dungeon - Explorers of Sky (Europe) (En,Fr,De,Es,It) | `?:AyCuHrGSJMKV4qja` | 1 |
| ds | Pokemon Mystery Dungeon - Explorers of Sky (Europe) (En,Fr,De,Es,It) (Wii U Virtual Console) | `?:AyCuHrGSJMKV4qja` | 1 |
| ds | Pokemon Mystery Dungeon - Explorers of Sky (USA) | `?:HauZn7x2QjAJGzPC` | 1 |
| ds | Pokemon Mystery Dungeon - Explorers of Sky (USA) (Wii U Virtual Console) | `?:HauZn7x2QjAJGzPC` | 1 |
| ds | Pokemon Mystery Dungeon - Explorers of Time (Europe) (En,Fr,De,Es,It) | `YFTP:VFUXYijc4Bbg8mQJ` | 51 |
| ds | Pokemon Ranger - Batonnage (Japan) | `YP2J:Q46SiKwLab3F9gyf` | 6 |
| ds | Pokemon Ranger - Batonnage (Japan) (Wii U Virtual Console) | `YP2J:Q46SiKwLab3F9gyf` | 6 |
| ds | Pokemon Ranger - Guardian Signs (Europe) (En,Fr,De,Es,It) | `B3RP:EHpVU5PBqA7Txi62` | 30 |
| ds | Pokemon Ranger - Guardian Signs (Europe) (En,Fr,De,Es,It) (Wii U Virtual Console) | `B3RP:EHpVU5PBqA7Txi62` | 30 |
| ds | Pokemon Ranger - Hikari no Kiseki (Japan) | `B3RJ:D7LygKnFdQHXStvj` | 6 |
| ds | Pokemon Ranger - Hikari no Kiseki (Japan) (Wii U Virtual Console) | `B3RJ:D7LygKnFdQHXStvj` | 6 |
| ds | Pokemon Ranger - Shadows of Almia (USA) | `YP2E:griUBMRWtExs4ZNS` | 6 |
| ds | Pokemon Ranger - Shadows of Almia (USA) (Demo) (Kiosk) | `YP2E:griUBMRWtExs4ZNS` | 6 |
| ds | Pokemon Ranger - Shadows of Almia (USA) (Wii U Virtual Console) | `YP2E:griUBMRWtExs4ZNS` | 6 |
| ds | Power Pro Kun Pocket 12 (Japan) (NDSi Enhanced) | `VPTJ:MhsFmCUuwDd75yTa` | 56 |
| ds | Power Pro Kun Pocket 12 (Japan) (Rev 1) (NDSi Enhanced) | `VPTJ:MhsFmCUuwDd75yTa` | 56 |
| ds | Power Pro Kun Pocket 13 (Japan) (NDSi Enhanced) | `VPLJ:9HwmJi5Zh7aPNz6x` | 29 |
| ds | Profesor Layton y el Futuro Perdido, El (Spain) | `C3JE:VvXqnr6DzFd3jKJY`, `C3JP:9nSG8H64BUVZacNh` | 2 |
| ds | Profesor Layton y la Caja de Pandora, El (Spain) | `YLTP:HdVqyAtMzv7puwnf` | 2 |
| ds | Profesor Layton y la Llamada del Espectro, El (Spain) | `BLFE:8ubgezRvYfrUmLHy`, `BLFP:k64wujqrceNzGaF9` | 2 |
| ds | Professeur Layton et l'Appel du Spectre (France) | `BLFE:8ubgezRvYfrUmLHy`, `BLFP:k64wujqrceNzGaF9` | 2 |
| ds | Professeur Layton et l'Appel du Spectre (France) (Demo) (Kiosk) | `BLFE:8ubgezRvYfrUmLHy`, `BLFP:k64wujqrceNzGaF9` | 2 |
| ds | Professeur Layton et la Boite de Pandore (France) | `YLTP:HdVqyAtMzv7puwnf` | 2 |
| ds | Professeur Layton et le Destin Perdu (France) | `C3JE:VvXqnr6DzFd3jKJY`, `C3JP:9nSG8H64BUVZacNh` | 2 |
| ds | Professor Layton and Pandora's Box (Europe) | `YLTP:HdVqyAtMzv7puwnf` | 2 |
| ds | Professor Layton and the Curious Village (USA) (Demo) (Kiosk) | `A5FE:E2dt4kTVpCsALrfS` | 2 |
| ds | Professor Layton and the Curious Village (USA, Australia) | `A5FE:E2dt4kTVpCsALrfS` | 2 |
| ds | Professor Layton and the Diabolical Box (USA) | `YLTE:4DKvPk6UCbAz9aSq` | 1 |
| ds | Professor Layton and the Last Specter (USA) | `BLFE:8ubgezRvYfrUmLHy`, `BLFP:k64wujqrceNzGaF9` | 2 |
| ds | Professor Layton and the Lost Future (Europe) | `C3JE:VvXqnr6DzFd3jKJY`, `C3JP:9nSG8H64BUVZacNh` | 2 |
| ds | Professor Layton and the Spectre's Call (Europe) | `BLFE:8ubgezRvYfrUmLHy`, `BLFP:k64wujqrceNzGaF9` | 2 |
| ds | Professor Layton and the Spectre's Call (Europe) (Demo) (Kiosk) | `BLFE:8ubgezRvYfrUmLHy`, `BLFP:k64wujqrceNzGaF9` | 2 |
| ds | Professor Layton and the Unwound Future (USA) | `C3JE:VvXqnr6DzFd3jKJY`, `C3JP:9nSG8H64BUVZacNh` | 2 |
| ds | Professor Layton e il Futuro Perduto, Il (Italy) | `C3JE:VvXqnr6DzFd3jKJY`, `C3JP:9nSG8H64BUVZacNh` | 2 |
| ds | Professor Layton e il Richiamo dello Spettro, Il (Italy) | `BLFE:8ubgezRvYfrUmLHy`, `BLFP:k64wujqrceNzGaF9` | 2 |
| ds | Professor Layton e il Richiamo dello Spettro, Il (Italy) (Demo) (Kiosk) | `BLFE:8ubgezRvYfrUmLHy`, `BLFP:k64wujqrceNzGaF9` | 2 |
| ds | Professor Layton e lo Scrigno di Pandora, Il (Italy) | `YLTP:HdVqyAtMzv7puwnf` | 2 |
| ds | Professor Layton en de Doos van Pandora (Netherlands) | `YLTP:HdVqyAtMzv7puwnf` | 2 |
| ds | Professor Layton en de Melodie van het Spook (Netherlands) | `BLFE:8ubgezRvYfrUmLHy`, `BLFP:k64wujqrceNzGaF9` | 2 |
| ds | Professor Layton en de Verloren Toekomst (Netherlands) | `C3JE:VvXqnr6DzFd3jKJY`, `C3JP:9nSG8H64BUVZacNh` | 2 |
| ds | Professor Layton und der Ruf des Phantoms (Germany) | `BLFE:8ubgezRvYfrUmLHy`, `BLFP:k64wujqrceNzGaF9` | 2 |
| ds | Professor Layton und die Schatulle der Pandora (Germany) | `YLTP:HdVqyAtMzv7puwnf` | 2 |
| ds | Professor Layton und die Verlorene Zukunft (Germany) | `C3JE:VvXqnr6DzFd3jKJY`, `C3JP:9nSG8H64BUVZacNh` | 2 |
| ds | Quiz Magic Academy DS (Japan) | `YZKJ:wgHphjqyeuP4DzXR` | - |
| ds | Quiz Magic Academy DS (Japan) (Rev 1) | `YZKJ:wgHphjqyeuP4DzXR` | - |
| ds | Quiz Magic Academy DS - Futatsu no Jikuuseki (Japan) | `BQ2J:StLE2ZJF4UifpzkK` | - |
| ds | Rittai Picross (Japan) | `C6PJ:rL4BZ3bcES2ApgDR` | 65 |
| ds | Rittai Picross (Japan) (Wii U Virtual Console) | `C6PJ:rL4BZ3bcES2ApgDR` | 65 |
| ds | RPG Tsukuru DS (Japan) (NDSi Enhanced) | `V29J:hdmkzpPYiNeVv3BJ` | - |
| ds | RPG Tsukuru DS+ - Create The New World (Japan) (NDSi Enhanced) | `VEBJ:gQEzJReYvH5qhLKf` | 2 |
| ds | Saka Tsuku DS - World Challenge 2010 (Japan) | `BSWJ:g2Suf7GHLjYd4wUQ` | - |
| ds | Samgukji DS 2 (Korea) | `A3FJ:2XScqVUhWdKt4Fys` | 60 |
| ds | Sangokushi DS 2 (Japan) | `A3FJ:2XScqVUhWdKt4Fys` | 60 |
| ds | Sangokushi DS 2 (Japan) (Rev 1) | `A3FJ:2XScqVUhWdKt4Fys` | 60 |
| ds | Shin Lucky Star Moe Drill - Tabidachi (Japan) | `ARTJ:ST8HupkRG6vwVB7q` | 36 |
| ds | Solatorobo - Sorekara Coda e (Japan) (NDSi Enhanced) | `VCDJ:MvYxUEbXDH6S9kJm` | 12 |
| ds | Spectrobes - Beyond the Portals (Europe) (En,Fr,De,Es,It,Nl) | `YV4P:r98h4zi6xSte7LYJ` | 1 |
| ds | Spectrobes - Beyond the Portals (Europe) (En,Fr,De,Es,It,Nl) (Beta) | `YV4P:r98h4zi6xSte7LYJ` | 1 |
| ds | Spectrobes - Beyond the Portals (USA) | `YV4E:SQ9CvB5V3kY7KaZz` | 1 |
| ds | Style Savvy (USA) | `AZLE:au4z3rYhyN6tEDLK` | 14 |
| ds | Style Savvy (USA) (Demo) (Kiosk) | `AZLE:au4z3rYhyN6tEDLK` | 14 |
| ds | Style Savvy (USA) (Wii U Virtual Console) | `AZLE:au4z3rYhyN6tEDLK` | 14 |
| ds | Sudoku DS - Nikoli no 'Sudoku' Ketteiban (Japan) | `YSUJ:4FY29ZXMHmV6SWRU` | 10 |
| ds | Super Kaseki Horider (Japan) (NDSi Enhanced) | `VDEJ:TbrKc3SJyXQfj2zd` | 7 |
| ds | Super Kaseki Horider (Japan) (Rev 1) (NDSi Enhanced) | `VDEJ:TbrKc3SJyXQfj2zd` | 7 |
| ds | Tacticslayer - Retainer Guard Senki (Japan) | `?:rDS359PpFqitVCwQ` | - |
| ds | Tokuten Ryoku Gakushuu DS - Koukou Juken 5 Kyouka Pack (Japan) (TQ8J) | `?:Jnr2cPvUh6djGTC8`, `?:b3e5BZ9rNSGvawWf` | - |
| ds | Tongari Boushi to Mahou no 365-nichi (Japan) | `YNNJ:tXmR4pkEwNVByguK` | 12 |
| ds | Tongari Boushi to Mahou no 365-nichi (Japan) (Rev 1) | `YNNJ:tXmR4pkEwNVByguK` | 12 |
| ds | Tongari Boushi to Mahou no Omise (Japan) | `BMOJ:YcD6LdAwyRxtQG8K` | 18 |
| ds | Tongari Boushi to Mahou no Omise (Japan) (Rev 1) | `BMOJ:YcD6LdAwyRxtQG8K` | 18 |
| ds | Tongari Boushi to Oshare na Mahou Tsukai (Japan) | `TB4J:yVDLG69rcRjdgfN2` | 48 |
| ds | Tongari Boushi to Oshare na Mahou Tsukai (Japan) (Rev 1) | `TB4J:yVDLG69rcRjdgfN2` | 48 |
| ds | Wagamama Fashion - Girls Mode (Japan) | `AZLJ:GkESmANg4hvieM6p` | 26 |
| ds | Wagamama Fashion - Girls Mode (Japan) (Wii U Virtual Console) | `AZLJ:GkESmANg4hvieM6p` | 26 |
| ds | Yu-Gi-Oh! - World Championship 2007 (Europe) (En,Ja,Fr,De,Es,It) | `AY7J:WtRiM3JZSbL7TKdU` | 33 |
| ds | Yu-Gi-Oh! - World Championship 2007 (USA) (En,Ja) | `AY7J:WtRiM3JZSbL7TKdU` | 33 |
| ds | Yu-Gi-Oh! - World Championship 2008 (Europe) (En,Ja,Fr,De,Es,It) | `?:A85qzyUEQkH7vDwK` | - |
| ds | Yu-Gi-Oh! - World Championship 2008 (Korea) (En,Ja,Ko) | `?:A85qzyUEQkH7vDwK` | - |
| ds | Yu-Gi-Oh! - World Championship 2008 (USA) (En,Ja) | `?:A85qzyUEQkH7vDwK` | 47 |
| ds | Yu-Gi-Oh! 5D's - Stardust Accelerator - World Championship 2009 (Europe) (En,Ja,Fr,De,Es,It) | `?:MGJPrpgnkhV28xe4` | - |
| ds | Yu-Gi-Oh! 5D's - Stardust Accelerator - World Championship 2009 (Japan) (En,Ja,Fr,De,Es,It) | `?:MGJPrpgnkhV28xe4` | 47 |
| ds | Yu-Gi-Oh! 5D's - Stardust Accelerator - World Championship 2009 (Korea) (En,Ja,Ko) | `?:MGJPrpgnkhV28xe4` | - |
| ds | Yu-Gi-Oh! 5D's - Stardust Accelerator - World Championship 2009 (Korea) (En,Ja,Ko) (Rev 1) | `?:MGJPrpgnkhV28xe4` | - |
| ds | Yu-Gi-Oh! 5D's - Stardust Accelerator - World Championship 2009 (USA) (En,Ja,Fr,De,Es,It) | `?:MGJPrpgnkhV28xe4` | - |
| ds | Yu-Gi-Oh! 5D's - World Championship 2010 - Reverse of Arcadia (Europe) (En,Ja,Fr,De,Es,It) | `?:P6WS9ChRZGyYAfVu` | - |
| ds | Yu-Gi-Oh! 5D's - World Championship 2010 - Reverse of Arcadia (Japan) (En,Ja,Fr,De,Es,It) | `?:P6WS9ChRZGyYAfVu` | 75 |
| ds | Yu-Gi-Oh! 5D's - World Championship 2010 - Reverse of Arcadia (Korea) (En,Ja,Ko) | `?:P6WS9ChRZGyYAfVu` | - |
| ds | Yu-Gi-Oh! 5D's - World Championship 2010 - Reverse of Arcadia (USA) (En,Ja,Fr,De,Es,It) | `?:P6WS9ChRZGyYAfVu` | - |
| ds | Yu-Gi-Oh! 5D's - World Championship 2011 - Over the Nexus (Europe) (En,Ja,Fr,De,Es,It) | `BYYJ:97vScFubNtfGWpd4` | 71 |
| ds | Yu-Gi-Oh! 5D's - World Championship 2011 - Over the Nexus (Japan) (En,Ja,Fr,De,Es,It) | `BYYJ:97vScFubNtfGWpd4` | 71 |
| ds | Yu-Gi-Oh! 5D's - World Championship 2011 - Over the Nexus (Korea) (En,Ja,Ko) | `BYYJ:97vScFubNtfGWpd4` | 71 |
| ds | Yu-Gi-Oh! 5D's - World Championship 2011 - Over the Nexus (USA) (En,Ja,Fr,De,Es,It) | `BYYJ:97vScFubNtfGWpd4` | 71 |
| ds | Yu-Gi-Oh! Duel Monsters - World Championship 2007 (Japan) (En,Ja,Fr,De,Es,It) | `AY7J:WtRiM3JZSbL7TKdU` | 33 |
| ds | Yu-Gi-Oh! Duel Monsters - World Championship 2008 (Japan) (En,Ja) | `?:A85qzyUEQkH7vDwK` | - |
| ds | Yumeiro Patissiere - My Sweets Cooking (Japan) | `?:LniHtAuG7CfVdJZa` | - |
| ds | Zac to Ombra - Maboroshi no Yuuenchi (Japan) | `BZQJ:cyuJxzw38GRLpfYA` | 1 |
| dsiware | Futo Sutando Tsuki - Banbura DX Rajio (Japan) | `?:gscxdJiVvL2qKTYQ` | - |
| wii | And-Kensaku (Japan) | `RVL-RK3J:u2LWbmTFr6ANKVQt`, `RVL-RK3J:uteVasqdYrC8Gx3b` | - |
| wii | Champion Jockey - G1 Jockey & Gallop Racer (Europe) | `?:3XB4Kn2jEJfpF78Q` | - |
| wii | Champion Jockey - G1 Jockey & Gallop Racer (USA) | `?:TynWR45eYMH9NXGF` | - |
| wii | Conduit 2 (Europe) (En,Fr,De,Es,It) | `RVL-SC2E:NTvwZJpncaDyU5jY`, `RVL-SC2E:U7ZVmyDW8B4dcMiL`, `RVL-SC2P:LmFrRXBW92DGgxzH`, `RVL-SC2P:vfCzyc3hQiRrUu7T` | - |
| wii | Conduit 2 (USA) (En,Fr,Es) | `RVL-SC2E:NTvwZJpncaDyU5jY`, `RVL-SC2E:U7ZVmyDW8B4dcMiL`, `RVL-SC2P:LmFrRXBW92DGgxzH`, `RVL-SC2P:vfCzyc3hQiRrUu7T` | - |
| wii | Daenantu Smash Brothers X (Korea) | `?:LeNKXTpZy9Y48swJ` | - |
| wii | Dairantou Smash Brothers X (Japan) | `?:LeNKXTpZy9Y48swJ` | 8 |
| wii | Dairantou Smash Brothers X (Japan) (Rev 1) | `?:LeNKXTpZy9Y48swJ` | 8 |
| wii | Fushigi no Dungeon - Fuurai no Shiren 3 - Karakuri Yashiki no Nemurihime (Japan) | `?:yCGM6XWw35Laej7r` | - |
| wii | G1 Jockey Wii 2008 (UK) | `RVL-R8GP:f8ZXhNkSLbxM6sQP` | - |
| wii | GI Jockey Wii 2008 (Japan) | `RVL-R8GJ:bRkzejCsm6LUhGH2` | - |
| wii | GTI Club - World City Race (Japan) | `?:z8MDh9i7gsdTaZWb` | - |
| wii | GTI Club Supermini Festa! (Europe) (En,Fr,De,Es,It,Nl) | `?:z8MDh9i7gsdTaZWb` | - |
| wii | GTI Club Supermini Festa! (USA) (En,Fr) | `?:z8MDh9i7gsdTaZWb` | - |
| wii | Minna no Joushiki Ryoku TV (Japan) | `?:NMLxGcQ4EKpwDrCs`, `?:rGeJiWB5NUgzA7Ly` | - |
| wii | Sing 4 - The Hits Edition (USA) (En,Fr,Es) | `RVL-SIHE:dQnpBLYHtyf8D6Kh` | - |
| wii | Super Smash Bros. Brawl (Europe, Australia) (En,Fr,De,Es,It) | `?:LeNKXTpZy9Y48swJ` | - |
| wii | Super Smash Bros. Brawl (Europe, Australia) (En,Fr,De,Es,It) (Rev 1) | `?:LeNKXTpZy9Y48swJ` | - |
| wii | Super Smash Bros. Brawl (USA) (Rev 1) | `?:LeNKXTpZy9Y48swJ` | - |
| wii | Super Smash Bros. Brawl (USA, Canada) (Rev 2) | `?:LeNKXTpZy9Y48swJ` | - |
| wii | Tales of Graces (Japan) | `?:EUyFhQ4RefPHGVT8`, `?:n37kvgX5jyHVDewQ` | - |
| wii | Tales of Graces (Japan) (Rev 2) | `?:EUyFhQ4RefPHGVT8`, `?:n37kvgX5jyHVDewQ` | - |
| wii | Worms - Battle Islands (Europe) (En,Fr,De,Es,It) | `?:8CJeDvNsjdYGV95T`, `?:FEgDMJ2YjP4yHzU3` | - |
| wii | Worms - Battle Islands (USA) (En,Fr,Es) | `?:8CJeDvNsjdYGV95T`, `?:FEgDMJ2YjP4yHzU3` | - |
| wii | Yu-Gi-Oh! 5D's - Duel Transer (Japan) (Rev 1) | `?:TXhPzveFi4W2c5Hg` | - |
| wii | Yu-Gi-Oh! 5D's - Duel Transer (USA) (En,Fr,Es) | `?:BqiLPnSyE3kvHMDV` | - |
| wii | Yu-Gi-Oh! 5D's - Master of the Cards (Europe) (En,Fr,De,Es,It) | `?:dCuhzsGW7FKiDX85` | - |
| wiiware | Alien Crush Returns (Europe) (WiiWare) | `?:u7bhTkB3pG9FNRUY` | - |
| wiiware | Alien Crush Returns (Japan) (WiiWare) | `?:u7bhTkB3pG9FNRUY` | - |
| wiiware | Alien Crush Returns (USA) (WiiWare) | `?:u7bhTkB3pG9FNRUY` | - |
| wiiware | Pokemon Fushigi no Dungeon - Ikuzo! Arashi no Boukendan (Japan) (WiiWare) | `?:ZH5ufUAag38i6EJn` | - |
| wiiware | Pokemon Fushigi no Dungeon - Mezase! Hikari no Boukendan (Japan) (Demo) (WiiWare) | `?:ZH5ufUAag38i6EJn` | - |
| wiiware | Pokemon Fushigi no Dungeon - Mezase! Hikari no Boukendan (Japan) (WiiWare) | `?:ZH5ufUAag38i6EJn` | - |
| wiiware | Pokemon Fushigi no Dungeon - Susume! Honou no Boukendan (Japan) (WiiWare) | `?:ZH5ufUAag38i6EJn` | - |
| wiiware | Rubik's Puzzle Galaxy - RUSH (Europe) (WiiWare) | `RVL-WZIP:fmrPQ592AGxkEqt6` | - |
| wiiware | Rubik's Puzzle Galaxy - RUSH (USA) (WiiWare) | `RVL-WZIE:63tiPTzmAwMu9Ldf` | - |
| wiiware | WarioWare D.I.Y. Showcase (USA) (WiiWare) | `RVL-WA4E:XHrACw4r` | 168 |
| wiiware | WarioWare Do it Yourself - Showcase (Europe) (WiiWare) | `RVL-WA4E:XHrACw4r` | 168 |
| wiiware | Yakuman Wii - Ide Yosuke no Kenkou Mahjong (Japan) (WiiWare) | `RVL-WAQJ:Ttx3ebMEwWJLQDV9` | - |

79 further games contain the DLS1 client but no login was found (the code is stored as a pointer, as in Fishing Resort above).

## Games with a GameSpy name

619 game names. Flags: `N` game name not in `game_list.tsv`, `S` secret not in the TSV, `I` Sake game ID not in the TSV, `K` GameStats key not in the TSV.

| Game name | Title | Platforms | Secret key | Game ID | GameStats | GameStats key | Sake | Flags |
|---|---|---|---|---|---|---|---|---|
| `12ironds` | 12Iron (DS) | ds | `RxXhtd` |  | tcp | `UnitSetItemPutOffAll`? |  |  |
| `3celsiuswii` | 3* Celsius (WiiWare) | wiiware | `xR1sEX` | `2539` | tcp+http | `LPthfFKJuQkxRPrvKZDL` |  |  |
| `3dpicrossds` | 3D Picross (DS) | ds | `uhXkFl` | `2394` | tcp+http | `rQbAENEWhAWKJqaTZMXE` |  |  |
| `3dpicrosseuds` | 3D Picross (EU) (DS) | ds | `UAX3WC` | `2836` | tcp+http | `HeThlZnlTnGSAwkyPXJH` |  |  |
| `3dpicrossUSds` | 3D Picross (US) (DS) | ds | `2IOxzX` | `2882` | tcp+http | `kBYJWkKgPdRlgcWAiUQE` |  |  |
| `3texCds` | Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl) | wii | `basePt`* |  |  |  |  | SN |
| `8ballstarsds` | 8-Ball Allstars (DS) | ds | `b6WiRo` | `1557` | tcp |  |  |  |
| `8cards` | Tokyo Friend Park II - Ketteiban - Minna de Chousen! Taikan Attraction! (Japan) | wii | `SBTrue`* |  | tcp+http |  |  | SN |
| `8Coords` | Deadly Creatures (USA) (En,Fr,Es) | wii | `8Color`* |  |  |  |  | SN |
| `8texCds` | Deadly Creatures (USA) (En,Fr,Es) | wii | `8pSize`* |  | tcp+http |  |  | SN |
| `9B7records` | UFC Personal Trainer - The Ultimate Fitness System (Europe) (En,Fr,De,Es,Nl) | wii | `nodeID`* |  | tcp+http |  |  | SN |
| `ac130` | AC-130: Operation Devastation | wii | `hunted`* |  |  | `WBCGetTGCWeightDummy`? |  | S |
| `acejokerUSds` | Mega Man Star Force 3: Black Ace/Red Joker (US) (DS) | ds | `ZS4JZy` | `2540` | tcp |  |  |  |
| `acrossingds` | Animal Crossing (DS) | ds | `h2P9x6` | `1259` | tcp | `gOAkBaBav5XHlGyUKOOD` |  |  |
| `acrossingwii` | Animal Crossing Wii (Wii) | wii | `Z7Fm9K` | `2187` | tcp | `NANDSimpleSafeCancel`? |  |  |
| `airwingsds` | Air Wings (DS) | ds | `5TTmMf` | `1362` | tcp |  |  |  |
| `aliencrashwii` | Alien Crash (WiiWare) | wiiware | `gRfsiO` | `2116` | tcp+http | `unKxBeovASBtNlIsfwyV` |  |  |
| `amfbowlingds` | AMF Bowling: Pinbusters! (DS) | ds | `c56nI8` | `1917` | tcp |  |  |  |
| `aoemythds` | Age of Empires: Mythologies (DS) | ds | `a9EK9F` | `2205` | tcp |  |  |  |
| `ardinokingds` | Ancient Ruler Dinosaur King (DS) | ds | `6wO62C` | `1670` | tcp | `ETaWxmilQKtokQxhdybM` |  |  |
| `arkanoidds` | Arkanoid DS (DS) | ds | `QxU6hI` | `1808` | tcp+http | `ObMMnFSdhtUsljehdpQf` |  |  |
| `arkaUSEUds` | Arkanoid DS (US/EU) (DS) | ds | `kORtxH` | `2102` | tcp+http | `lVXgAlibzUjotpQrGlMw` |  |  |
| `asobids` | Asobi Taizen (DS) | ds | `1L77RN` | `1337` | tcp+http | `ANUFPGFWrocBIUxNeKcZ` |  |  |
| `Asonpartywii` | Asondewakaru THE Party/Casino (Wii) | wii | `g4hp4x` | `1875` | tcp |  |  |  |
| `assultwii` | Assult (Wii) | wiiware | `6AStwk` | `2231` | tcp+http | `umLAElYFUJQIIiIrtLpt` |  |  |
| `avatar` | Avatar | ds wii | `fToken` `scores`* |  | url | `UILayerSpriteTextNds`? |  | S |
| `badwords` | Hannah Montana - Music Jam (USA) | ds | `Hsparx`* |  |  |  |  | SN |
| `bandbrosds` | Daiggaso! Band Brothers DX (DS) | ds dsiware | `yvcEXe` | `1443` | tcp |  | url |  |
| `bandbrosEUds` | Daiggaso! Band Brothers DX (EU) (DS) | ds | `WrU6Ov` | `2649` | tcp |  | url |  |
| `batwars2wii` | Battalion Wars II (Wii) | wii | `XvB2pu` | `1568` | tcp | `ARCGetStartAddrInMem`? |  |  |
| `bbangminids` | Big Bang Mini (DS) | ds | `ErZPG8` | `2138` | tcp+http | `sjEsHZzcvEJBpTqpfCkt` |  |  |
| `bbladeds` | Bay Blade (DS) | ds | `7TUkXB` | `2376` | tcp+http | `WORaoIHJyzniwEHZbnaB` |  |  |
| `bboarderswii` | Battle Boarders (WiiWare) | wiiware | `Z5pkm2` | `2234` | tcp+http | `wUwoeGYXGwlFewmsSkni` |  |  |
| `bbobblewii` | Bubble Bobble Wii (WiiWare) | wiiware | `IdTzGr` | `2295` | tcp+http | `VmTAPtYxXBGmMwmkOspP` |  |  |
| `bejeweled2wii` | Bejeweled 2 (Wii) | wiiware | `83V7wq` |  | tcp+http | `WLWOdshqrvkVHessEFgr` |  |  |
| `bewarewii` | Beware (WiiWare) | wiiware | `iTHrhz` | `2821` | tcp |  |  |  |
| `bittripwii` | Bit.Trip Complete (Wii) | wii | `Sz414M` |  | tcp+http | `UzrMYFEZYvcqhaTPXEyf` |  |  |
| `bldragondds` | Blue Dragon D (DS) | ds | `HPN6nJ` |  | tcp |  |  |  |
| `bldragonds` | Blue Dragon (DS) | ds | `iICaoP` | `1995` | tcp |  |  |  |
| `bldragoneuds` | Blue Dragon EU (DS) | ds | `WsdhMJ` |  | tcp |  |  |  |
| `bldragonfds` | Blue Dragon F (DS) | ds | `4GLxnr` |  | tcp |  |  |  |
| `bldragonids` | Blue Dragon I (DS) | ds | `zvpxQy` |  | tcp |  |  |  |
| `bldragonNAds` | Blue Dragon - Awakened Shadow | ds | `1mJhT4` | `2977` | tcp |  |  |  |
| `bldragonsds` | Blue Dragon S (DS) | ds | `kqc1U3` |  | tcp |  |  |  |
| `bleach1EUds` | Bleach DS (EU) (DS) | ds | `9AxT0s` | `1718` | tcp |  |  |  |
| `bleach1USds` | Bleach DS (US) (DS) | ds | `d4wISd` | `1701` | tcp |  |  |  |
| `bleach2ds` | Bleach DS 2: Requiem in the black robe (DS) | ds | `Txc4SQ` | `1511` | tcp+http | `rWfAVgTphvtbdAuTwsTi` |  |  |
| `bleach2EUds` | Bleach DS 2: Requiem in the black robe (EU) (DS) | ds | `B0veR8` | `2178` | tcp+http | `ZcmTyCAIAtHKRRKzbDjQ` |  |  |
| `bleach2USds` | Bleach DS 2 (US) (DS) | ds | `7xEJsp` | `1702` | tcp+http | `QkOxENusXhiiFWrQfciJ` |  |  |
| `bleach2wii` | BLEACH Wii2 (Wii) | wii | `hTswOX` | `2218` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `bleachds` | Bleach (DS) | ds | `5BuVRR` | `1299` | tcp |  |  |  |
| `blkuzushiwii` | THE Block Kuzushi - With the Stage Creation feature (Wii) | wii | `Fi1p8K` | `1977` | tcp+http | `BpRptTXRxeYWprTHFelz` |  |  |
| `blockrushwii` | Blockrush! (WiiWare) | wiiware | `LbsgGO` | `2592` | tcp+http | `qcLISTrzbGfcjwrBELOL` |  |  |
| `blurds` | Blur (DS) | ds | `E8xJSw` | `3560` | tcp |  | url | I |
| `blzrdriverds` | Blazer Drive (DS) | ds | `n9HLOG` | `2252` | tcp |  |  |  |
| `bmbermanexdsi` | Bomberman Express (DSiWare) | dsiware | `nhQakb` | `2751` | tcp+http | `weSMPHksherEIgmKahyN` |  |  |
| `bokujomonods` | Bokujo Monogatari DS2: Wish-ComeTrue Island (DS) | ds | `mM94Uc` | `1428` | tcp+http | `IyiJlXWxveIBkankkDaK` |  |  |
| `bokujyods` | Bokujyo Monogatari Himawari Shoto wa Oosawagi! (DS) | ds | `O5ZdFP` | `1812` | tcp+http | `ZdtxZJpvrLzzgMBUFyrd` |  |  |
| `bokujyomonds` | Bokujyo Monogatari Youkoso! Kaze no Bazzare (DS) | ds | `aydHX0` | `2272` | tcp |  |  |  |
| `bokutwinvilds` | Bokujyo Monogatari Twin Village (DS) | ds | `z9VMe9` | `2873` | tcp |  |  |  |
| `bomberman20ds` | Bomberman 2.0 (DS) | ds | `JZ2s7T` | `2083` | tcp+http | `EGPfnpYJkKEOHpbkfqNA` |  |  |
| `bombermanslds` | Bomberman Story/Land DS | ds | `9dG7KP` | `1349` | tcp |  |  |  |
| `bombls2ds` | Touch! Bomberman Land 2 / Bomberman DS 2 (DS) | ds | `8BuVqr` | `1694` | tcp+http | `lUJtkWkDXhZtZvMWphlm` |  |  |
| `bouwnds` | Karaoke Joysound Wii (USA) (WiiWare) | wiiware | `altTag`* |  |  |  |  | SN |
| `bspiritsds` | Battle Spirits (DS) | ds | `rFSr5s` |  | tcp |  |  |  |
| `buckshotwii` | Buck Shot (Wii) | wii | `p6QgFH` |  | tcp+http | `pzifbxMnmHinQhoIQSon` |  |  |
| `cadZ2JPwii` | Caduceus Z2 (Wii) | wii | `Z5bgxv` | `1837` | tcp+http | `tbkdRClCifXWHeJiLpVo` |  |  |
| `captsubasads` | Captain tsubasa (DS) | ds | `A738z3` | `2922` | tcp |  |  |  |
| `cardgamesbds` | Card Games - The Classics (Europe) (En,Fr,De,Es,It) | ds | `4rcSUc`* |  | tcp |  |  | SN |
| `cardherods` | Card Hero DSi (DS) | dsiware | `FRzL49` | `2615` | tcp | `UeVVUuwVUfVgeGVVvDVf`? |  |  |
| `cardheroesds` | Card Heroes (DS) | ds | `xnSA6P` | `1739` | tcp+http |  |  |  |
| `carnivalkwii` | Carnival King (WiiWare) | wiiware | `iTuqoN` | `2424` | tcp+http | `LQOvrAyoXUeCrhAwQqAG` |  |  |
| `Cfields` | UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es) | wii | `Hlimit`* |  | tcp+http |  |  | SN |
| `chesschalwii` | Chess Challenge! (WiiWare) | wiiware | `EU1zXz` | `2585` | tcp+http | `dSMexBownHkeWWvfZIKs` |  |  |
| `chesswii` | Wii Chess (Wii) | wii wiiware | `X8qanS` | `1963` | tcp |  |  |  |
| `chocobombds` | Chocobo & Magic Book (DS) | ds | `FP75Oy` | `1459` | tcp |  |  |  |
| `chocotokids` | Shido to Chocobo no Fushigina Dungeon Tokiwasure no Meikyu DS+(DS) | ds | `yfVdWO` | `2317` | tcp |  |  |  |
| `chocotokiwii` | Chocobo no Fushigina Dungeon: Toki-Wasure no Meikyu (Wii) | wii | `uxXJS3` | `1829` | tcp |  |  |  |
| `civrevods` | Sid Meier's Civilization Revolution (DS) | ds | `o3WUx2` | `1857` | tcp |  |  |  |
| `cod5victoryds` | Call of Duty 5: Victory (DS) | ds | `z8ooR0` | `2144` | tcp |  |  |  |
| `cod5wii` | Call of Duty 5 (Wii) | wii | `XSq2xz` | `2222` | tcp |  |  |  |
| `cod7ds` | Call of Duty 7 (DS) | ds | `qMrpGp` |  | tcp+http | `zNkntcjnjhHBdEIwhpbo` |  |  |
| `codmw2ds` | Call of Duty: Modern Warfare 2 (DS) | ds | `0DzDcW` | `2729` | tcp |  |  |  |
| `codprojorlds` | Call of Duty - Modern Warfare 3 - Defiance (DS) | ds | `HfhmfO` |  | tcp+http | `DMSNakbmGAxdCBGOuDSC` |  |  |
| `colcourseds` | Collision Course (DS) | ds | `T9aQ3K` | `2602` | tcp+http | `upRdUBOSNNwzYZNfzTMe` |  |  |
| `Connect24Friends` | Pop (Japan) (WiiWare) | wiiware | `CBlind`* |  | tcp+http |  |  | SN |
| `contactds` | Contact JPN (DS) | ds | `quPooS` | `1323` | tcp |  |  |  |
| `contactusds` | Contact US (DS) | ds | `pEldCc` | `1416` | tcp |  |  |  |
| `Coords` | Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl) | wii | `Coords`* |  | tcp+http |  |  | SN |
| `coords` | Nintendo DSi Shop (USA) (En,Fr,Es) (System) | dsiware | `altKey`* |  |  |  |  | SN |
| `cpenguin2wii` | Club Penguin 2 (Wii) | wii | `Nu3Uqi` | `2487` |  | `ARCGetStartAddrInMem`? |  |  |
| `crystalw1wii` | Crystal - Defender W1 (WiiWare) | wiiware | `U9J7QC` | `2405` | tcp+http | `dZdzWJBGTHzmuDgpQzZE` |  |  |
| `crystalw2wii` | Crystal - Defender W2 (WiiWare) | wiiware | `AqCvfz` | `2406` | tcp+http | `PckvurxcIWmEwuHOBFaz` |  |  |
| `cstaisends` | Chotto Sujin Taisen (DS) | dsiware | `0LTCe3` | `2467` | tcp |  |  |  |
| `cuesportswii` | Cue Sports (WiiWare) | wiiware | `rNBacr` | `2219` | tcp |  |  |  |
| `culdceptds` | Culdcept DS (DS) | ds | `6qUoZg` | `1894` | tcp |  |  |  |
| `cusrobousds` | Gekitoh! Custom Robo (DS) (US) | ds | `pO5zuq` | `1536` | tcp |  |  |  |
| `custoboeuds` | Custom Robo (EU) (DS) | ds | `hZCuTq` | `1538` | tcp |  |  |  |
| `Customrobods` | Custom Robo DS (DS) | ds | `MH0EK4` | `1333` | tcp |  |  |  |
| `cvania08ds` | Castlevania 2008 (DS) | ds | `SwO9Jn` | `2018` | tcp |  |  |  |
| `CVjudgmentwii` | Castlevania: Judgment (Wii) | wii | `9te6Ua` | `2146` | tcp+http | `AjEGRpvhOXrveYHzLkVH` |  |  |
| `dartspartywii` | Darts Wii Party (Wii) | wii | `xyHrNT` | `2538` | tcp+http | `hTXdFTIfkMwRCREKPBWB` |  |  |
| `dawnheroesds` | Dawn of Heroes (DS) | ds | `HpsSGM` | `2663` | tcp |  |  |  |
| `decasport2wii` | Deca Sports 2 (Wii) | wii | `pSFeW6` | `2588` | tcp+http | `ygBDxjBVFAiJjlgvVPhj` |  |  |
| `decasport3wii` | Deca Sports 3 (Wii) | wii | `rKsv8q` | `2914` | tcp+http | `sAwBlNANMQaaqsJNJDPm` |  |  |
| `Decathletesds` | Decathletes (DS) | ds | `ry7e63` | `2092` | tcp+http | `UIFJCQMFdzBCuJQXSGJG` |  |  |
| `decsprt3euwii` | Deca Sports 3 (Europe) (Wii) | wii | `BvkTE8` |  | tcp+http | `MhxeBKFXXrjWHpHJHGev` |  |  |
| `decsprt3nawii` | Deca Sports 3 (NA) (Wii) | wii | `6mMxER` |  | tcp+http | `qBZuedCncnozLnGIvnln` |  |  |
| `dental2ds` | dental2 (DS) | ds | `NQP31X` | `3026` | tcp |  | url |  |
| `derbydogwii` | Derby Dog (WiiWare) | wiiware | `I8HL3T` | `2352` | tcp+http | `ZbMfzWQNDSlMukTPWJVO` |  |  |
| `dexplorerds` | Dungeon Explorer (DS) | ds | `8mqApN` | `1615` | tcp |  |  |  |
| `dfriendsEUds` | Disney Friends DS (EU) | ds | `AoJWo6` | `1802` | tcp |  |  |  |
| `digichampds` | Digimon Championship (DS) | ds | `lDiK3f` | `1999` | tcp |  |  |  |
| `digichampKRds` | Digimon Championship (KOR) (DS) | ds | `KbWB9w` | `2306` | tcp |  |  |  |
| `digichampUSds` | Digimon Championship (US) (DS) | ds | `TiuO7K` | `2151` | tcp |  |  |  |
| `Digidwndskds` | Digimon World Dawn/Dusk (DS) | ds | `SEmI1f` | `1741` | tcp |  |  |  |
| `digimonsleds` | Digimon Story Lost Evolution (DS) | ds | `mB26Li` | `2910` | tcp |  |  |  |
| `digistoryds` | Digimon Story (DS) | ds | `n5t4VH` | `1352` | tcp |  |  |  |
| `digisunmoonds` | Digimon Story Sunburst/Moonlight (DS) | ds | `6DPXX9` | `1592` | tcp |  |  |  |
| `digiwrldds` | Digimon World DS (DS) | ds | `MLh2Hn` | `1471` | tcp |  |  |  |
| `dinerdashwii` | Diner Dash (WiiWare) | wiiware | `4rTdD2` | `2476` | tcp+http | `nvimrnaUuuLkfrktdYZp` |  |  |
| `dinokingEUds` | Ancient Ruler Dinosaur King (EU) (DS) | ds | `0E0awE` | `1933` | tcp |  |  |  |
| `dinokingUSds` | Dinosaur King (US) (DS) | ds | `8DgStx` | `1946` | tcp |  |  |  |
| `disfriendsds` | Disney Friends DS (DS) | ds | `VNTp6E` | `1659` | tcp |  |  |  |
| `dkracingds` | Diddy Kong Racing DS (DS) | ds | `VBr5Sm` | `1545` | tcp |  |  |  |
| `doraemonds` | Doraemon Nobita no Shinmakai Daiboken DS (DS) | ds | `P6nKJz` | `1522` | tcp |  |  |  |
| `Doragureidods` | Doragureido (DS) | ds | `x10zDJ` | `1569` | tcp+http | `TIAjNTIQsbTPqLAbRVcN` |  |  |
| `Downloads` | Hannah Montana - Music Jam (USA) | ds | `Videos`* |  |  |  |  | SN |
| `dqmonjkr2plds` | Dragon Quest Monsters Joker 2 Plus version (DS) | ds | `NhsIqO` |  | tcp |  |  |  |
| `dqmonjoker2ds` | Dragon Quest Monsters: Joker 2 (DS) | ds | `MXsuQS` | `2122` | tcp |  |  |  |
| `dqmonjokerds` | Dragon Quest Monsters: Joker (DS) | ds | `5dOqvD` | `1447` | tcp |  |  |  |
| `draculagolds` | Akumajou Dracula: Gallery of Labyrinth (DS) | ds | `1VyHxN` | `1448` | tcp | `aFtWejFDLDDDDDDDDdfV`? |  |  |
| `draglade2ds` | Custom Beat Battle: Draglade 2 (DS) | ds | `cTbHQV` | `2125` | tcp+http | `ZxqJjYzDfhZHqrWMnetH` |  |  |
| `dragladeds` | Draglade (DS) | ds | `wPb9aW` | `1805` | tcp+http | `eVphkMeOYAjzzntVdxQk` |  |  |
| `dragladeEUds` | Draglade (EU) (DS) | ds | `fpEnOg` | `1893` | tcp+http | `BPYwlBlUHiYSNfPfjMjw` |  |  |
| `dragonbzUSwii` | Dragonball Z: Tenkaichi 3 (US) (Wii) | wii | `5tRJqr` | `1807` | tcp+http | `TrLIEtuzsvehLFotgvhC` |  |  |
| `dragonbzwii` | Dragonball Z (Wii) | wii | `oHk248` | `1648` | tcp+http | `iMDuHUzzOKorIxNXOiRW` |  |  |
| `dragquestsds` | Dragon Quest S (DSiWare) | dsiware | `r6ToyA` | `2662` | tcp |  |  |  |
| `drmariowii` | Dr. Mario (WiiWare) | wiiware | `BvQyb2` | `1581` | tcp+http | `FRFCvNXiZGQgfbWudVoP` |  |  |
| `dsakurads` | Dragon Sakura DS (DS) | ds | `Sw2t7F` | `1500` | tcp+http | `qyJoUjMVuFMObzDyoInH` |  |  |
| `dsnattest` | ds nat test | dsiware | `L74dSk` | `1210` |  |  |  |  |
| `dstallionds` | Derby Stallion DS (DS) | ds | `1fNr6d` | `1976` | tcp+http | `KLLGXSmLKkKQcQVxApFN` |  |  |
| `DSwars2ds` | DS Wars 2 (DS) | ds | `fF4Wtd` | `1793` | tcp+http | `SqjRjgtBldqjVDNShTRS` |  |  |
| `ducatimotods` | Ducati Moto (DS) | ds | `i9Duh0` | `1918` | tcp |  |  |  |
| `dwctest` | DWC NintendoTest App | ds dsiware vc wii wiiware | `d4q9GZ` | `1408` | tcp | `hxBfMOkOvlOHpUGfQlOb` | url |  |
| `dynamiczanwii` | Dynamic Zan (Wii) | wii | `JKoAWz` | `2779` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `ecocreatureds` | Eco-Creatures: Save the Forest (DS) | ds | `61JwLu` | `1882` | tcp+http | `CpLVAtLnlmIzyNyHElfx` |  |  |
| `ecolisEUds` | Ecolis (EU) (DS) | ds | `uCaiU4` | `1964` | tcp+http |  |  |  |
| `ecorisds` | Ecoris (DS) | ds | `dL9zd8` | `1730` | tcp+http | `EWzaKrwQgtjDmOKEblZx` |  |  |
| `eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeedcba` | Lettriq - Evaluez Votre QI Lettrique (France) | ds |  |  |  | `EJRXYabcdeeeeeeeeeee`* |  | KN |
| `ekorisu2ds` | Ekorisu 2 (DS) | ds | `FzODdr` | `2373` | tcp+http | `VatxckIjmHhhPGMTQJmv` |  |  |
| `elebitsds` | Elebits DS - Kai to Zero no Fushigi na Bus (DS) | ds | `bVEhC3` | `1996` | tcp |  |  |  |
| `elecrailds` | Momotaro Electric Railway World (DS) | ds | `MTT5av` |  | tcp |  |  |  |
| `elements` | Elements | channel ds dsiware wii | `cookie` `coords` `embeds` `frames` `hspace` `images`* |  | tcp | `HTMLDirectoryElement`? |  | S |
| `elemonsterds` | Elemental Monster (DS) | ds | `26pNrL` | `1560` | tcp+http | `joiDYCOxxnWznxbqoQwE` |  |  |
| `elevenkords` | World Soccer Winning Eleven DS (KOR) (DS) | ds | `qiM82O` | `1624` | tcp |  |  |  |
| `EoonlineIds` | Sonic & Sega All-Stars Racing (Europe) (En,Fr,De,Es,It) | wii | `E6this`* |  | tcp+http |  |  | SN |
| `escviruswii` | Escape Virus (WiiWare) | wiiware | `gWke73` | `2551` | tcp+http | `DHxzXUofUDmzdRztJshS` |  |  |
| `evosoc08USds` | Pro Evolution Soccer 2008 (US) (DS) | ds | `nV87bl` | `1864` | tcp |  |  |  |
| `exciteracewii` | Excite Racing (Wii) | wii | `WLrMtU` | `2486` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `ExclusionIds` | EA Sports Active 2 - Personal Trainer (USA) (En,Fr,Es) | wii | `DayKey`* |  |  |  |  | SN |
| `exitds` | Hijyoguchi: EXIT DS (DS) | ds | `Ip6JF2` | `1955` | tcp+http | `IAtqZfveHxnAAJPqwiuU` |  |  |
| `famfishwii` | Family Fishing (Wii) | wii | `oG4QPH` |  | tcp+http | `tgmvnFVwzAAqsKTcDQAG` |  |  |
| `famista09ds` | Pro Yakyu Famista DS 2009 (DS) | ds | `OkJhLi` | `2472` | tcp |  |  |  |
| `famista2010ds` | Famista 2010 (DS) | ds | `bdhXZm` | `2872` | tcp |  |  |  |
| `famstadiumwii` | Family Stadium Wii (Wii) | wii | `s75Uvn` | `1878` | tcp |  |  |  |
| `fantcubewii` | Fantastic Cube (WiiWare) | wiiware | `2wDUcM` | `2881` | tcp+http | `bmONTWhLVzGBXtwnAaqw` |  |  |
| `fesds` | Watchever (Germany) (Channel) | channel | `OzCfCn`* |  |  |  |  | SN |
| `ffantasy3ds` | Final Fantasy III (DS) | ds | `6cidXe` | `1375` | tcp | `MBMogNetSelectPerson`? |  |  |
| `ffantasy3euds` | Final Fantasy III - EU (DS) | ds | `9zRsJF` | `1571` | tcp | `MBMogNetSelectPerson`? |  |  |
| `ffantasy3usds` | Final Fantasy III - US (DS) | ds | `6Ta8ww` | `1454` | tcp | `MBMogNetSelectPerson`? |  |  |
| `ffccechods` | Final Fantasy Crystal Chronicles: Echos of Time (Wii/DS) | ds wii | `qO9rGZ` | `2347` | tcp | `CASMStateAttackStart`? |  |  |
| `ffcryschronds` | Final Fantasy: Crystal Chronicles - Ring of Fate (DS) | ds | `z9WMZJ` | `1509` | tcp | `CASMStateAttackStart`? |  |  |
| `fffffffffffffffffffff` | Godfather, The - Blackhand Edition (Europe) | wii |  |  |  | `AttitudeMayaDataFfff`* |  | KN |
| `fifa08ds` | FIFA 08 Soccer (DS) | ds | `zLTgc4` | `1803` | tcp+http | `yUNcQjjpogRoFYsSvgbP` |  |  |
| `fifa09ds` | FIFA 09 Soccer (DS) | ds | `5VxqMN` | `2233` | tcp+http | `xLlCCLfeRqQSNjkQpALD` |  |  |
| `fifasoc10ds` | FIFA Soccer 10 (DS) | ds | `ZULq4H` | `2652` | tcp+http | `LpwwbXTTVCJLtLSakXeo` |  |  |
| `fifasoc11ds` | FIFA Soccer 11 (DS) | ds | `7NLfQN` |  | tcp+http | `DGoNuAGDRlCatwfwfCcb` |  |  |
| `fireemblemds` | Fire Emblem DS (DS) | ds | `pTLtHq` | `1939` | tcp | `UnitSetItemPutOffAll`? |  |  |
| `fishresortwii` | Fishing Resort (Wii) | wii | `B8FKk1` |  | tcp+http |  |  |  |
| `flashanzands` | Flash Anzan Doujou (DS) | ds | `61pARy` | `1682` | tcp+http | `psXkZbcCggspNGIAlXmI` |  |  |
| `fmasterwtwii` | Fishing Master: World Tour (Wii) | wii | `07pDGe` | `2310` | tcp+http | `aDEdyCFufDJhgzvmbgDo` |  |  |
| `foreverbl2wii` | Forever Blue 2 (Wii) | wii | `Ly8iAL` | `2653` | tcp | `CDlphActSklCorkScrew`? |  |  |
| `foreverbwii` | Forever Blue (Wii) | wii | `K7bZgf` | `1765` | tcp | `CPtnrActSklCorkScrew`? |  |  |
| `fstarzerods` | Fantasy Star ZERO (DS) | ds | `knJOIz` | `2270` | tcp |  |  |  |
| `fstreetv3ds` | FIFA Street v3 (DS) | ds | `d46hQk` | `1892` | tcp |  |  |  |
| `fullmatcgds` | Fullmetal Alchemist Trading Card Game (DS) | ds | `fGRd5f` | `1657` | tcp |  |  |  |
| `furaishi3wii` | Furai no Shiren 3 Karakuri Yashiki no Nemuri Hime (Wii) | wii | `xK58W8` | `1832` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `fushigidun5ds` | Fushigi no Dungeon Furai no Shiren 5 Fortune | ds | `T3uWSz` |  | tcp |  |  |  |
| `fushigidunds` | Fushigi no Dungeon Furai no Shiren 4 Kami no Me to Akama no Heso (DS) | ds | `VVNqVT` | `2780` | tcp |  |  |  |
| `fuusuibands` | Fuusuiban (DS) | ds | `Gu3FCH` | `1552` | tcp |  |  |  |
| `fxtrainingds` | FX Training DS (DS) | ds | `tXkDai` | `2474` | tcp+http | `TBcwKubJYdkVIykKgTUc` |  |  |
| `fxtrainlvds` | FX TRAINING DS-LV (DS) | ds | `N543Aq` |  | tcp+http | `WevQSShOLOAsCyrOMKdM` |  |  |
| `gauntletds` | Gauntlet (DS) | ds | `wUq7fL` | `2020` | tcp+http | `uEKcPNHxPwXqNIKDpoZT` |  |  |
| `getAds` | Tiger Woods PGA Tour 11 (USA) | wii | `getAds`* |  |  |  |  | SN |
| `gh4ghitswii` | Guitar Hero 4: Greatest Hits (Wii) | wii | `lUHbE5` | `2590` | tcp | `DLCDownloadSongAsync`? |  |  |
| `gh4metalwii` | Guitar Hero 4: Metallica (Wii) | wii | `m8snqf` | `2450` | tcp | `DLCDownloadSongAsync`? |  |  |
| `gh4vhalenwii` | Guitar Hero 4: Van Halen (Wii) | wii | `yDGso1` | `2549` | tcp | `DLCDownloadSongAsync`? |  |  |
| `ghero4wii` | Guitar Hero 4 (Wii) | wii | `xcJsPA` | `2305` | tcp | `DLCDownloadSongAsync`? |  |  |
| `ghostsquadwii` | Ghost Squad (Wii) | wii | `lq8to9` | `1698` | tcp+http | `guAjSJbNccCNtOdadnZP` |  |  |
| `girlsds` | Girls (DS) | ds | `hKe82J` | `1607` | tcp |  | url |  |
| `girlskoreads` | Girls_Korea (DS) | ds | `QiFGmi` | `2932` | tcp |  | url |  |
| `girlssecEUds` | Winx Club Secret Diary 2009 (EU) (DS) | ds | `nySkKx` | `2346` | tcp |  |  |  |
| `girlssecretds` | Girls Secret Diary (DS) | ds | `kNcVft` | `1726` | tcp |  |  |  |
| `gloftpokerwii` | Gameloft Poker (WiiWare) | wiiware | `NtKG3P` | `2183` | tcp+http | `NUKFWIDpfxyzhRxqpils` |  |  |
| `gmtest` | Test / demo / temporary | wii wiiware | `HA6zkS` | `1` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `gokakuds` | Maru Goukaku - Shikaku Dasshu! Special Takken Shiken | ds |  |  | tcp+http | `TeQxSAEKVjHgBSERaIvK` |  |  |
| `gokakufs2ds` | Maru Goukaku - Shikaku Dasshu! Special Kaigo Fukushisi Shiken | ds |  |  | tcp+http | `rxKIKGNHXPYDlhTVwhFF` |  |  |
| `gokakufsds` | Maru Goukaku - Shikaku Dasshu! Special Shakai Fukushishi Shiken (Japan) | ds |  |  | tcp+http | `qSBVfxidxwRxidkyvDMb`* |  | KN |
| `gokuidsi` | Gokui (DSiWare) | dsiware | `yQLxLL` | `2738` | tcp+http | `YdHEEIVqQMSEzoMEulMY` | url |  |
| `gopetsvids` | GoPets: Vacation Island (DS) | ds | `DQ5xwk` | `1501` | tcp |  |  |  |
| `gradiusrbwii` | Gradius ReBirth (WiiWare) | wiiware | `ZXCd6z` | `2267` | tcp+http | `jpaXIKZyCqKxRAXtzQsV` |  |  |
| `greconfswii` | Ghost Recon Future Soldier (Wii) | wii | `pGGdAd` |  | tcp+http | `onbkxIzlLDhuZxbufgEq` |  |  |
| `gsTiaKreisDS` | Genso Suikokuden TiaKreis (DS) | ds | `p4oT53` | `1819` | tcp+http | `mPqvTqqDMHDkVltLQjbY` |  |  |
| `gtacwarsds` | Grand Theft Auto: Chinatown Wars (DS) | ds | `nm4V4b` | `1938` | tcp |  |  |  |
| `gticsfestwii` | GTI Club Supermini Festa (Wii) | wii | `DN9tTG` | `2837` | tcp+http | `fzJjooIbRlSCmXasiNnW` |  |  |
| `guinnesswrds` | Guinness World Records: The Video Game (DS) | ds | `iwTBGk` | `2051` | tcp |  | url |  |
| `guinnesswrwii` | Guinness World Records: The Video Game (Wii) | wii | `x0oPvh` | `2052` | tcp | `ARCGetStartAddrInMem`? | url |  |
| `guitarh3wii` | Guitar Hero 3 (Wii) | wii | `O5imMd` | `1798` | tcp |  |  |  |
| `guitarh3xpwii` | Guitar Hero 3 Expansion Pack (Wii) | wii | `xkrTOa` | `1967` | tcp |  |  |  |
| `GunMahjongZds` | Kidou Gekidan Haro Ichiza Gundam Mah-jong+Z (DS) | ds | `XL3iSh` | `1656` | tcp+http | `LuGUEgZhxwYJvMyoWQZo` |  |  |
| `gunnylamacwii` | GUNBLADE NY & L.A. MACHINEGUNS (Wii) | wii | `CeF2yx` | `2895` | tcp+http | `LmmcGAVlhzBPxpcTsTia` |  |  |
| `gwgalaxiesds` | Geometry Wars Galaxies (DS) | ds | `85buOw` | `1758` | tcp+http | `TjgDzBRMjMixdkvHBybN` |  |  |
| `gwgalaxieswii` | Geometry Wars Galaxies (Wii) | wii | `o3G7J2` | `1759` | tcp+http | `skfuakJASBMyukGDAIJk` |  |  |
| `Happinuds` | Happinuvectorone! (DS) | ds | `DqO198` | `1306` | tcp |  |  |  |
| `harbunkods` | Harlequin Bunko (DS) | ds | `renLKS` | `2668` | tcp+http | `GHmCpuQyXTYRoWdoFThF` |  |  |
| `harmoon2ds` | Harvest Moon DS 2 (EU) (DS) | ds | `5rNkAv` | `1949` | tcp+http | `HPnDsBJRSyXwKukFvXdX` |  |  |
| `harmoon2kords` | Harvest Moon 2 Korea (DS) | ds | `Gn1cxG` | `2981` | tcp+http | `xsCIakzUyTUJHeeUwzdY` |  |  |
| `harmooniohds` | Harvest Moon : Island of Happiness (US) (DS) | ds | `iCyIlW` | `1948` | tcp+http | `TJwFVuWaOKCpgpGFISTc` |  |  |
| `hastpaint2wii` | Greg Hastings Paintball 2 (Wii) | wii | `yt6N8J` | `2823` | tcp+http | `lZFVSupUPAzVPwtbZRcV` |  |  |
| `hdsds` | Clubhouse Games (USA) (En,Fr,De,Es,It) | ds | `SsJQQ3`* |  | tcp+http |  |  | SN |
| `heiseikyods` | Heisei Kyoiku Iinkai DS Zenkoku Touitsu Moshi Special (DS) | ds | `4zBVda` | `1877` | tcp+http | `vcqwnKGkxDgFNRqQpgPK` |  |  |
| `heroesmanads` | Seiken Densetsu: Heroes of Mana (DS) | ds | `8lrZB5` | `1494` | tcp | `CallTrsForLoopVBlank`? |  |  |
| `heroeswii` | Heroes (Wii) | wii | `vaKmz5` | `2864` | tcp+http | `JSzHEFLtUGEbOlGdeMex` |  |  |
| `Hfields` | Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl) | wii | `rpName`* |  |  |  |  | SN |
| `hookagainwii` | Hooked Again! (Wii) | wii | `7LR7m6` | `2624` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `hookedEUwii` | Hooked! Real Motion Fishing (EU) (Wii) | wii | `qLaV1p` | `1785` | tcp |  |  |  |
| `hookedfishwii` | Hooked! Real Motion Fishing (Wii) | wii | `q7ghtd` | `1782` | tcp |  |  |  |
| `hooploopwii` | HooperLooper (WiiWare) | wiiware | `4b2QnG` | `2807` | tcp+http | `YFrQlVidGLdMtsGrOHjV` |  |  |
| `hoopworldwii` | Hoopworld (Wii) | wiiware | `mZSW86` | `2859` | tcp+http | `cDZtlLjXrcVtfzUVuupA` |  |  |
| `hsmusicalds` | High School Musical (DS) | ds dsiware | `Em72Cr` | `1738` | tcp | `MSFPlttVBlankHandler`? |  |  |
| `idolmasterds` | The Idolmaster DS (DS) | ds | `oIRn8T` | `2372` | tcp+http | `jRpiqcyXUtKeFalrDtJU` |  |  |
| `idraculawii` | iDracula (WiiWare) | wiiware | `v1xcTU` | `2781` | tcp+http | `sIHjYoJWpnKmDSWaCfSZ` |  |  |
| `igowii` | Igo (Wii) (WiiWare) | wiiware | `ikN1qM` | `2271` | tcp |  |  |  |
| `imagineartds` | Imagine: Artist (DS) | ds | `Jb87QW` | `2709` | tcp |  | url |  |
| `imaginejdds` | Imagine: Jewelry Designer (DS) | ds | `Co6Ih6` | `2708` | tcp |  | url |  |
| `inazumawii` | Inazuma Eleven GO Strikers 2013 (Wii) | wii | `bF43nv` |  | tcp+http | `CKwQtrjozoITlPtPvOCE` |  |  |
| `itadakistds` | Itadaki Street DS (DS) | ds | `5AesfG` | `1638` | tcp |  |  |  |
| `itadakistwii` | Itadaki Street (Wii) | wii | `vr0klL` |  | tcp | `ARCGetStartAddrInMem`? |  |  |
| `jbond08wii` | James Bond 2008 (Wii) | wii | `50hs18` | `2230` | tcp | `ADSSpeedReductionYaw`? |  |  |
| `jbond2009ds` | James Bond 2009 (DS) | ds | `asL1Wh` | `2730` | tcp |  |  |  |
| `jbondmv2ds` | James Bond Non Movie 2 (2010) (DS) | ds | `4AiRCn` | `2983` | tcp |  |  |  |
| `JFVAflashanzands` | Minna de Flash Anzan DS (Japan) (Rev 1) | ds | `61pARy`* |  | tcp+http |  |  | SN |
| `jikkyonextwii` | Jikkyo Powerful Pro Yakyu NEXT (Wii) | wii | `6WH0CV` | `2386` | tcp+http | `WnRARCEkajZmkwHVrsex` |  |  |
| `jikkyopprowii` | Jikkyo Powerful Pro Yakyu Wii Kettei ban (Wii) | wii | `FVeCbl` | `1913` | tcp | `ARCGetStartAddrInMem`? |  |  |
| `jikkyoprowii` | Jikkyo Powerful Pro Yakyu Wii (Wii) | wii | `TKmp3m` | `1713` | tcp | `ARCGetStartAddrInMem`? |  |  |
| `jissenpachwii` | Jissen Pachinko Slot (Wii) | wii | `5tc98w` | `1636` | tcp+http | `bGbrECyKgcVJhXSqVfip` |  |  |
| `jmpEds` | Legend of Zelda, The - Phantom Hourglass (Europe) (En,Fr,De,Es,It) (Demo) (Kiosk) | ds | `jmpEds`* |  | tcp |  |  | SN |
| `jockracereu` | Champion Jockey - G1 Jockey & Gallop Racer (EU) (Wii) | wii | `eG1kq5` |  | tcp+http | `VtAkZsUVippVXSuAjtcR` |  |  |
| `jockracerna` | Champion Jockey - G1 Jockey & Gallop Racer (NA) (Wii) | wii | `yNVo3W` |  | tcp+http | `nnDpIvHwBhpkMRaLmBTq` |  |  |
| `jockracerwii` | Champion Jockey - G1 Jockey & Gallop Racer (JP) (Wii) | wii | `haVAVM` |  | tcp+http | `LWXOOOUHcWDsddgPkhgc` |  |  |
| `jumpsstars2ds` | Jump Super Stars 2 (DS) | ds | `VXkOdX` | `1433` | tcp |  |  |  |
| `justsingds` | Just Sing! (DS) | ds | `hwg1XV` | `2785` | tcp+http | `RMecaCRfacfaNZfDfuNt` |  |  |
| `jyankenparwii` | Jyanken (rock-paper-scissors) Party Paradise (WiiWare) | wiiware | `t2ge59` | `2933` | tcp+http | `nzafYKMYjpukYJrRbWuq` |  |  |
| `Jyotrainwii` | Minna de Jyoshiki Training Wii (Wii) | wii | `bRtr3p` | `1660` | tcp |  | url |  |
| `karajoy3wii` | Karaoke JOYSOUND Wii Ver3.0 (Wii) | wii | `D4B7zM` |  | tcp | `ARCGetStartAddrInMem`? |  |  |
| `kateifestds` | Katei Kyoshi Hitman Reborn DS Vongole Festival Online (DS) | ds | `kJcEq8` | `2686` | tcp |  |  |  |
| `katekyohitds` | katekyo hitman REBORN! DS FLAME RUMBLE XX (DS) | ds | `9kXaZG` | `2924` | tcp |  |  |  |
| `keenracerswii` | Keen Racers (WiiWare) | wiiware | `9McTZh` | `2927` | tcp |  |  |  |
| `kingbeetlesds` | The King of Beetles Mushiking Super Collection (DS) | ds | `9mTZtW` | `1647` | tcp+http | `uFgwQMObHYvqDuJpRWBD` |  |  |
| `kkhrebornwii` | Katei Kyoshi Hitman REBORN! Kindan no Yami no Delta (Wii) | wii | `76Trpf` | `2269` | tcp+http | `ehcCVmvtNnlRtVSJtvdM` |  |  |
| `kodawar2010ds` | Kodawari Saihai Simulation Ochanoma Pro Yakyu DS 2010 Verison (DS) | ds | `dXZiwq` | `2953` | tcp |  |  |  |
| `koinudewii` | Koinu de Kururin Wii (WiiWare) | wiiware | `GyW0xG` | `2334` | tcp+http | `mtSFfwWTIFSokFULpbIK` |  |  |
| `konductrads` | Konductra (DS) | ds | `odc8Ps` | `1403` | tcp |  |  |  |
| `kororinpa2wii` | Kororinpa 2 (Wii) | wii | `aWybXG` | `2203` | tcp+http | `NNxqIZNfoCfaBtNrWShl` |  |  |
| `koshien2ds` | PowerPro Pocket Koshien 2 (DS) | ds | `UKdPFf` | `1320` | tcp | `CDBDtGTvwGuwwGvVwGwE`? |  |  |
| `kqmateDS` | KaitoranmaQ Mate! (DS) | ds | `8dEm7s` | `1998` | tcp |  |  |  |
| `Kssounds` | Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl) | wii | `KMthis`* |  |  |  |  | SN |
| `kurikurimixds` | Kuri Kuri Mix DS (DS) | ds | `Q25SLf` | `1537` | tcp |  |  |  |
| `laststorywii` | The Last Story (Wii) | wii | `2sapf3` |  | tcp+http | `ObYnBUEJZyZjEVrjqxjJ` |  |  |
| `Leaderboards` | Tom Clancy's Ghost Recon (USA) (En,Fr,Es) | wii | `Points`* |  | tcp+http |  |  | SN |
| `leaderboards` | Rock Band 2 (USA) | wii | `ObjRef`* |  |  |  |  | SN |
| `linksds` | Links (DS) | ds | `9TKvyS` | `1926` | tcp |  |  |  |
| `locIds` | Just Dance 2014 (Europe) (En,Fr,De,Es,It,Nl) | wii | `locIds`* |  | url |  |  | SN |
| `lonposUSwii` | Lonpos (US) (WiiWare) | wiiware | `AtQIeu` | `2335` | tcp+http | `vWgwPYnuqePiOVpgxUvQ` |  |  |
| `lonposwii` | Lonpos (WiiWare) | wiiware | `L08ik8` | `2017` | tcp+http | `vTMYXNvkCuKnjKAIdAzT` |  |  |
| `lostmagicds` | Lost Magic (DS) | ds | `eI0Rml` | `1300` | tcp |  |  |  |
| `lostmagicwii` | Lost Magic Wii (Wii) | wii | `hQrVFm` | `2009` | tcp+http | `wnXgtopARMwluQsGvWVM` |  |  |
| `lovegolfwii` | Wii Love Golf (Wii) | wii | `mToBwA` | `1781` | tcp | `ARCGetStartAddrInMem`? |  |  |
| `lozphourds` | The Legend of Zelda: Phantom Hourglass (DS) | ds | `t8RsDb` | `1590` | tcp |  |  |  |
| `luckystar2ds` | Lucky Star 2 (DS) | ds | `BFxkaz` | `1462` | tcp |  |  |  |
| `lumark3eyesds` | Luminous Ark 3 Eyes (DS) | ds | `65yvsC` | `2876` | tcp |  |  |  |
| `luminarc2ds` | Luminous Arc 2 Will (DS) | ds | `e8O5aA` | `1871` | tcp |  |  |  |
| `luminarc2EUds` | Luminous Arc 2 Will (EU) (DS) | ds | `lJsN7I` | `2687` | tcp |  |  |  |
| `luminarc2USds` | Luminous Arc 2 Will (US) (DS) | ds | `9kIcv6` | `2316` | tcp |  |  |  |
| `luminarcUSds` | Luminous Arc (US) (DS) | ds | `aI8FCJ` | `1717` | tcp |  |  |  |
| `luxor` | Luxor | wii | `IDLING` `SENOBI`* |  | tcp | `ARCGetStartAddrInMem`? |  | S |
| `madden08ds` | Madden NFL 08 (DS) | ds | `wFuf7q` | `1749` | tcp |  |  |  |
| `madden09ds` | Madden NFL 09 (DS) | ds | `yOuECC` | `2103` | tcp |  |  |  |
| `madeinoreds` | Made in Ore (DS) | ds | `6vwCT1` | `2050` | tcp |  | url |  |
| `mahjongkcds` | Mah-Jong Kakuto Club (DS) | ds wii | `eBtrQN` | `1382` | tcp | `CMPConnectSleepState`? |  |  |
| `mariokartds` | Mario Kart (DS) | ds | `yeJ3x8` | `1238` | tcp |  |  |  |
| `mariokartwii` | Mario Kart Wii (Wii) | channel wii | `9r3Rmy` | `1687` | tcp | `LevelSelectStageNULL`? | url |  |
| `mariosprtwii` | Mario Sports MIX (Wii) | wii | `TpMQw7` |  | tcp |  |  |  |
| `marveltcardds` | Marvel Trading Card Game (DS) | ds | `GkWfL7` | `1453` | tcp |  |  |  |
| `mcdcrewds` | McDonald's DS Crew Development Program (DS) | ds | `8qTI8b` | `2324` | tcp+http | `nuRGAKJLZJGrJODHCsJh` |  |  |
| `mdamiiwalkds` | Minna de Aruku! Mii Walk (DS) | ds | `8c2EoW` | `1942` | tcp+http | `ihmGGXLYnspoDIieKoPq` |  |  |
| `mdungeonds` | Mysterious Dungeon: Shiren the Wanderer DS (DS) | ds | `KqfKOx` | `1446` | tcp |  |  |  |
| `mebiuswii` | Mebius Drive (WiiWare) | wiiware | `T0zyn9` | `2554` | tcp+http | `CZGDVYLOGpvAwFUmshQI` |  |  |
| `mechamotedsi` | Mechamote Iincho 4 (DSi) | ds | `Wws1g2` |  | tcp+http |  |  |  |
| `medarotds` | MedaRot DS (DS) | ds | `n8UPyi` | `2371` | tcp |  |  |  |
| `megaman10wii` | Mega Man 10 (WiiWare) | wiiware | `th2moV` | `2794` | tcp+http | `KRPWbnMCGgIZiKpQPyhi` |  |  |
| `megaman9wii` | Mega Man 9 (WiiWare) | wiiware | `r6PBov` | `2121` | tcp+http | `cSEnUqBywpFNpIFRqPqi` |  |  |
| `megamansfds` | Mega Man Star Force (US) (DS) | ds | `r2zQPw` | `1641` | tcp |  |  |  |
| `megamansfeuds` | Mega Man Star Force (EU) (DS) | ds | `8wlN9C` | `1686` | tcp |  |  |  |
| `mekurucawii` | Mekuruca (WiiWare) | wiiware | `fUq0HT` | `2631` | tcp+http | `RWNsLDTzLNRWinjxyVWy` |  |  |
| `memansf2EUDS` | Mega Man Star Force 2: Zerker x Shinobi / Saurian (EU) | ds | `ZqlkTy` | `2177` | tcp |  |  |  |
| `memansf2USDS` | Mega Man Star Force 2: Zerker x Shinobi / Saurian (US) | ds | `ZAO34c` | `2007` | tcp |  |  |  |
| `metalfight3ds` | Metal Fight Bay Blade DS3 (DS) | ds | `2zAHRT` |  | tcp+http | `KMjUbiQKKtusqwnErvnA` |  |  |
| `mezasetm2wii` | Mezase!! Tsuri Master 2 (Wii) | wii | `hfBxDP` | `2003` | tcp+http | `aDEdyCFufDJhgzvmbgDo` |  |  |
| `mfightbbueuds` | Metal Fight Bay Blade ULTIMATE Europe (DS) | ds | `3wN0b2` |  | tcp+http | `wttTywBdqagkFyvXjquJ` |  |  |
| `mfightbbukds` | Metal Fight Bay Blade ULTIMATE Korea (DS) | ds | `tmVmhR` |  | tcp+http | `VZHhyCkyeOtcsSQCOnTm` |  |  |
| `mfightbbultds` | Metal Fight Bay Blade ULTIMATE (DS) | ds | `v2cC6e` | `2749` | tcp+http | `xIDxRqPSLZQwviUtMBxa` |  |  |
| `mfightbbunads` | Metal Fight Bay Blade ULTIMATE North America | ds | `XN3D12` |  | tcp+http | `iKqijDKpHpEoWeNzoyXk` |  |  |
| `mh3uswii` | Monster Hunter 3 (US/EU) (Wii) | wii | `IwkoVF` | `2900` | url | `ARCGetStartAddrInMem`? |  |  |
| `micchannelwii` | Mic Chat Channel (Wii) | channel | `wkvBfX` | `2253` | tcp | `WBCGetTGCWeightDummy`? | url |  |
| `mini4wdds` | Mini 4WD DS (DS) | ds | `XMGZia` | `2403` | tcp |  |  |  |
| `mlb2k9ds` | Major League Baseball 2K9 Fantasy All-Stars (DS) | ds | `8Z34m5` | `2202` | tcp+http | `DJETCiFVqfnYwKvdRheI` |  |  |
| `MLBallstarsds` | Major League Baseball Fantasy All-Stars (DS) | ds | `KT8yGE` | `1821` | tcp+http | `zzJkrhOlFQJhXfHjnxZF` |  |  |
| `mleatingJPwii` | Major League Eating: The Game (JPN) (WiiWare) | wiiware | `4T0Tcg` | `2362` | tcp+http | `dFbRVYbKOKrsqXKkgqzD` |  |  |
| `mleatingwii` | Major League Eating: The Game (EU/US) (WiiWare) | wiiware | `lcUrQg` | `2093` | tcp+http | `zretSJcfTdRJPiaPAXmW` |  |  |
| `mmadnesswii` | Military Madness (WiiWare) | wiiware | `Ok1Lrl` | `2584` | tcp+http | `oSzvfEmVIbJvONMGEtui` |  |  |
| `mmartracewii` | Mega Mart Race (WiiWare) | wiiware | `NCAq3G` | `2232` | tcp |  |  |  |
| `mmvdkds` | Mini Mario vs Donkey Kong (DS) | ds | `d8Wm37` | `1374` | tcp |  | url |  |
| `mogumonwii` | Tataite! Mogumon (WiiWare) | wiiware | `yKTavT` | `2401` | tcp+http | `vzwDRbtJQLfGbBWBTqzN` |  |  |
| `momo2010wii` | Momotaro Dentetsu 2010 Nendoban (Wii) | wii | `2lbGXb` | `2614` | tcp+http | `ccJaKMEnCJmhhMFKLKVL` |  |  |
| `momoden16wii` | Momotaro Dentetsu 16 - Hokkaido Daiido no Maki! (Wii) | wii | `TuDtif` | `1695` | tcp+http | `EmptUSjgNLSHWRxkCHbY` |  |  |
| `momotaro20ds` | Momotaro Dentetsu 20 Shuunen (DS) | ds | `gPy2cd` | `2107` | tcp |  |  |  |
| `monfarm2ds` | Monster Farm DS 2 (DS) | ds | `IvFJw0` | `2063` | tcp |  |  |  |
| `monhunter3wii` | Monster Hunter 3 (JPN) (Wii) | wii | `mO984l` | `2664` | tcp | `ARCGetStartAddrInMem`? |  |  |
| `monhuntergwii` | Monster Hunter G (Wii) | wii | `hyCk2c` | `2475` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `monkmayhemwii` | Maniac Monkey Mayhem (WiiWare) | wiiware | `wMe9tQ` | `2318` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `monlabwii` | Monster Lab (Wii) | wii | `8Lypy2` | `2037` | tcp | `CIPannerReturnToZero`? |  |  |
| `monracersds` | Monster Racers (DS) | ds | `Uo295H` | `2350` | tcp+http | `uuwZoRPdFquRizLpAWcV` |  |  |
| `monsterfarmds` | Monster Farm DS (DS) | ds | `Qhcw9n` | `1466` | tcp |  |  |  |
| `moritashogids` | Morita Shogi DS (DS) | ds | `rqz1dU` | `1473` | tcp+http | `AqjFJBkZsHNVVPKVlUXY` |  |  |
| `mplayer` | MPlayer | wii | `3xYjaU` | `19` | url | `AMVMeshEmelementInfo`? |  |  |
| `mprimeds` | Metroid Prime Hunters (DS) | ds | `Dh1PpC` | `1272` | tcp |  |  |  |
| `ms2012wii` | Mario & Sonic at the London 2012 Olympic Games (Wii) | wii | `Obdwap` |  | tcp+http | `PHGNtRfxhuYjQYHfzDng` |  |  |
| `mschargedwii` | Mario Strikers Charged (Wii) | wii | `B4LdGW` | `1556` | tcp+http | `DbfBialvJznkQWYuOrRa` |  |  |
| `MSolympicds` | Mario & Sonic at the Olympic Games (DS) | ds | `kK9ibq` | `1719` | tcp+http | `ZRjuVtqwNiPvedLhpBcA` |  |  |
| `MSolympicwii` | Mario & Sonic at the Olympic Games (Wii) | wii | `i6lEcz` | `1746` | tcp+http | `kyYszdUlxukYsLNpDHPJ` |  |  |
| `mswinterds` | Mario & Sonic at the Olympic Winter Games (DS) | ds | `uyEG4g` | `2309` | tcp+http | `YKffqxaDpJfzCGOTWaAo` |  |  |
| `mswinterwii` | Mario & Sonic at the Olympic Winter Games (Wii) | wii | `O53Z7t` | `2307` | tcp+http | `wHObufWoGKwuDiFJTfoF` |  |  |
| `mua2wii` | Marvel Ultimate Alliance 2: Fusion (Wii) | wii | `QizM3A` | `2387` | tcp+http | `xgRNRnruSSzYaLonbpNf` |  |  |
| `mukoubuchids` | Mukoubuchi - Goburei, Shuryoudesune (DS) | ds | `2yK3lC` | `1535` | tcp |  |  |  |
| `mvsdk25ds` | Mario vs Donkey Kong 2.5 (DS) | dsiware | `ko7R42` | `2448` | tcp |  | url |  |
| `mxvatvutEUwii` | MX vs ATV Untamed (EU) (Wii) | wii | `9vF1oO` | `2008` | tcp+http | `eflPRsDWKWIewSlNsUer` |  |  |
| `mxvsatvutwii` | MX vs ATV Untamed (Wii) | wii | `fuA9hK` | `1921` | tcp+http | `nltRKrnzkaCNTjMTtbMt` |  |  |
| `mysecretsds` | My Secrets (DS) | ds | `Cz5NpG` | `1778` | tcp | `GTQuickFreeDragActor`? |  |  |
| `mysimsflyerds` | MySims Flyers (DS) | ds | `intJay` | `2951` | tcp | `MSFPlttVBlankHandler`? |  |  |
| `mysimsflyEUds` | MySims Flyers EU (DS) | ds | `AhABRa` | `2952` |  |  |  |  |
| `nameneverds` | Nameless Neverland (DS) | ds | `oL7dO2` | `1763` | tcp |  |  |  |
| `naruto5ds` | NARUTO: Saikyou Ninja Daikesshuu 5 (DS) | ds | `TZlbyZ` | `1467` | tcp |  |  |  |
| `narutoex4wii` | NARUTO SHIPPUDEN GEKITOU NINJATAISEN ! EX4 (Wii) | wii | `t1galt` |  | tcp+http | `mwmFHUEPUbSpvhePZREl` |  |  |
| `Narutonin2ds` | Naruto: Path of the Ninja 2 (DS) | ds | `c0DRrn` | `2124` | tcp |  |  |  |
| `narutor3euwii` | Naruto Shippuden: Clash of Ninja Revolution 3 EU (Wii) | wii | `64ncJ9` | `2838` | tcp+http | `NRiWvhRuFNzIcNxhqdHz` |  |  |
| `narutorev3wii` | Naruto Shippuden: Clash of Ninja Revolution 3 (Wii) | wii | `2bLXrL` | `2587` | tcp+http | `tLHcteihUpWjHwbTHBpK` |  |  |
| `narutorpg3ds` | Naruto RPG 3 (DS) | ds | `bBPaXO` | `1359` | tcp |  |  |  |
| `nba2k10wii` | NBA 2K10 (Wii) | wii | `qWpDTI` | `2681` | tcp |  |  |  |
| `nba2k11wii` | NBA 2K11 (Wii) | wii | `LX3m8L` |  | tcp |  |  |  |
| `Netherlands` | TouchMaster (Europe) (En,Fr,De,Es,It) | ds wii wiiware | `Sweden`* |  | tcp |  |  | SN |
| `nfsmwucoverds` | Need for Speed Most Wanted: Undercover (DS) | ds | `qxwQMf` | `2312` | tcp+http | `NXUmetpeVNSTfzTjbZAC` |  |  |
| `nfsprostds` | Need for Speed Pro Street (DS) | ds | `1Xq6Ru` | `1771` | tcp+http | `ZrUCMfZQvLcSfxSXvSfv` |  |  |
| `nhl2k10wii` | NHL 2K10 (Wii) | wii | `UzhSDM` | `2682` | tcp | `VCARCHIVERePositions`? |  |  |
| `nhl2k11wii` | NHL 2K11 (Wii) | wii | `iBcCbU` |  | tcp | `VCARCHIVERePositions`? |  |  |
| `nights2wii` | NiGHTS: Journey of Dreams (Wii) | wii | `Wo9FKJ` | `1779` | tcp+http | `CYcKZpBPTZhTrkVFNgAP` |  |  |
| `ninjagaidends` | Ninja Gaiden: Dragon Sword (DS) | ds | `4VMtoU` | `1858` | tcp+http | `iRaLFNpKPvVpYVVxySXS` |  |  |
| `nitrobikewii` | Nitrobike (Wii) | wii | `viBXma` | `1811` | tcp | `CBMPECollisionVolume`? |  |  |
| `noahprods` | Noah's Prophecy (DS) | ds | `aP8x4A` | `1872` | tcp+http | `mivOnIcsxoJqAhdFskdU` |  |  |
| `nobunagapktds` | Nobunaga no Yabou DS Pocket Senshi (DS) | ds | `t8SaPD` | `1997` | tcp+http | `AwVGwTQMNNPYYgRsaiCm` |  |  |
| `noeuds` | Ultimate Band (Europe) (En,Fr,De,Es,It,Nl) | wii | `Nippel`* |  | tcp+http |  |  | SN |
| `npids` | Just Dance Kids 2014 (Europe, Australia) (En,Fr,Es) | wii | `uint32`* |  |  |  |  | SN |
| `Nushizurids` | Nushizuri DS Yama no megumi Kawa no seseragi | ds | `nKShDp` | `1386` | tcp |  |  |  |
| `okirakuwii` | Okiraku Daihugou Wii (WiiWare) | wiiware | `LdIyFm` | `2555` | tcp+http | `KlQryTfZFTDGPgiCWvDY` |  |  |
| `onepiece2ds` | One Piece (DS) | ds | `l4iS9L` |  | tcp+http | `qnfrnyeLsIJEpjDzdQui` |  |  |
| `openseasonds` | OpenSeason DS (DS) | ds | `MpxbPX` | `1363` | tcp |  |  |  |
| `opfor` | Opposing Force | wii | `YDYBNE` | `496` |  | `WBCGetTGCWeightDummy`? |  |  |
| `othellods` | Othello de Othello DS | ds | `VrRUK1` | `2127` | tcp+http | `LKeIvUPHfyaCmAUESNes` |  |  |
| `othellowii` | Othello (WiiWare) | wiiware | `uV8aBd` | `2877` | tcp+http | `AwznAgtznXDkhundVMkm` |  |  |
| `otonatrainds` | Imasara hitoniwa kikenai Otona no Jyoshikiryoku Training DS (DS) | ds | `G8skCH` | `1461` | tcp+http | `RArnWUzZUOrIzNnRQiGd` |  |  |
| `otonazenshuds` | Otona no DS Bungaku Zenshu (DS) | ds | `nWsT7z` | `1753` | tcp+http | `pWdZhtdSJLlEtsymyOxm` |  |  |
| `overturnwii` | Overturn (WiiWare) | wiiware | `GLXJR8` | `2407` | tcp+http | `LeJYExfqMtmPYZbuCoIu` |  |  |
| `pandeponds` | Panel De Pon DS (DS) | ds | `y0zg9C` | `1472` | tcp+http | `PZewTnTlQzJeQhJYsPSv` |  |  |
| `pangmagmichds` | Pang: Magical Michael (DS) | ds | `ccXnxb` | `2950` | tcp+http | `HSCPQDFIEoKaSEPCWMjE` |  |  |
| `penginhimids` | Pengin himitsu oukoku (DS) | ds | `cAA9Kl` |  | tcp+http | `bHpencCSKMcETeNMdQda` |  |  |
| `petz09ds` | Petz Catz/Dogz/Hamsterz/Babiez 2009 (DS) | ds | `kLg8PL` | `2689` | tcp |  | url |  |
| `PGbounds` | UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es) | wii | `PZthis`* |  | tcp+http |  |  | SN |
| `phybaltraiwii` | Physiofun Balance Trainer (WiiWare) | wiiware | `nb1GZR` | `2913` | tcp+http | `oqpBltGRXLTjIZDwrxPW` |  |  |
| `picrossds` | Picross (DS) | ds | `5TLWnF` | `1468` | tcp+http | `JATsleIXSmWTwYtJHeQa` |  |  |
| `pitcrewwii` | Pit Crew Panic (WiiWare) | wiiware | `M2FFnb` | `2207` | tcp+http | `HDhabgKrsnCddOOmKNLm` |  |  |
| `plandmajinds` | Professor Layton and Majin no Fue (DS) | ds | `BThDbL` | `2826` | tcp |  |  |  |
| `playgroundds` | Playground (DS) | ds | `o6JWLk` | `2999` | tcp |  | url |  |
| `pokedngnwii` | Pokemon Dungeon (Wii) | wiiware | `AKikuw` | `2643` | tcp | `zjzrhOVXZKLHNspYpGoR` |  |  |
| `pokedungeonds` | Pokemon Fushigi no Dungeon (DS) | ds | `SVbm3x` | `1654` | tcp | `TXqjDDOLhPySKSztgBHY` |  |  |
| `pokemondpds` | Pokemon Diamond-Pearl (DS) | ds | `1vTlwb` | `1344` | tcp | `sAdeqWo3voLeC5r16DYv` |  |  |
| `pokemonplatds` | Pokemon Platinum (DS) | ds | `IIup73` | `2227` | tcp | `uLMOGEiiJogofchScpXb` |  |  |
| `popwii` | Pop (WiiWare) | wiiware | `cQbQkV` | `1991` | tcp+http | `FgqysuETTbeRqNOJRUMr` |  |  |
| `postpetds` | PostPetDS Yumemiru Momo to Fushigi no Pen (DS) | ds | `126D8H` | `2748` | tcp |  |  |  |
| `PowaPPocketds` | PowaProkun Pocket10 (DS) | ds | `Mz5dau` | `1655` | tcp+http | `vqUpIbKPOBdGtlLYGTux` |  |  |
| `powerkoushds` | Powerful Koushien (DS) | ds | `nTHkC7` | `2827` | tcp+http | `wcAjDpxBYoHFaLVsEEiA` |  |  |
| `powprokundsi` | PowerPro-kun Pocket 13 (DSi) | ds | `ntDCsp` |  | tcp+http | `MGciIieQOsydTHfStgYm` |  |  |
| `ppkpocket11ds` | PowerPro-kun Pocket 11 (DS) | ds | `cstLhz` | `2217` | tcp+http | `tsEmtoKXfVmWQRRBvxjR` |  |  |
| `ppropocket14` | PowerPro-kun Pocket 14 (DSi) | ds | `L1AZBB` |  | tcp+http | `EGZWUsLRPnbDyXwWWuPl` |  |  |
| `preystarsds` | Prey The Stars (DS) | ds | `NrSO9m` | `1510` | tcp |  |  |  |
| `propocket12ds` | PowerPro-kun Pocket 12 (DS) | ds | `98gFV2` | `2660` | tcp+http | `ClqBGWPFAiCooeEmjsox` |  |  |
| `proyakyuds` | Pro Yakyu Famisute DS (DS) | ds | `Nv5Em6` | `1764` | tcp |  |  |  |
| `PSounds` | UFC Personal Trainer - The Ultimate Fitness System (Europe) (En,Fr,De,Es,Nl) | wii | `FGroup`* |  | tcp+http |  |  | SN |
| `ptacticsds` | Panzer Tactics (DS) | ds | `Wcs0GP` | `1444` | tcp+http | `DAdvWguqeUudXxVPBJpn` |  |  |
| `puffinsds` | Puffins: Island Adventures (DS) | ds | `ckiZ8C` | `2333` | tcp+http | `PxDaXwdUqWYauOgeeaGN` |  |  |
| `puyo2wii` | Puyo Puyo Tsu (Wii) | vc | `S33ip8` |  | tcp | `ARCGetStartAddrInMem`? |  |  |
| `puyopuyo20ds` | Puyo Puyo!! - Puyopuyo 20th Anniversary (DS) | ds wii | `ZoMcPo` |  | tcp+http | `NVHozzbWHZkMKdBlNNtS` |  |  |
| `puyopuyo7ds` | PuyoPuyo 7 (DS/Wii) | ds wii | `1SeVl7` | `2604` | tcp+http | `cXyhQjWHQRQejbfTwblV` |  |  |
| `puyopuyods` | Puyo Puyo! (DS) | ds | `9bx1UP` | `1460` | tcp+http | `BbHaDyEWeMvrEgBDpWEy` |  |  |
| `puyowii` | Puyo Puyo (Wii) | vc | `M8k3Hd` |  | tcp | `ARCGetStartAddrInMem`? |  |  |
| `puzzlemojiwii` | Kotoba no Puzzle Moji Pittan Wii (WiiWare) | wii wiiware | `0Um7ap` | `1943` | tcp |  |  |  |
| `puzzlernumds` | Puzzler Number Placing Fun & Oekaki Logic 2 (DS) | ds | `JpBkl8` | `1905` | tcp+http | `bFnbLgniVxWcFyJeCpzk` |  |  |
| `puzzshangwii` | Puzzle Games Shanghai Wii (WiiWare) | wiiware | `33NTu6` | `2404` | tcp+http | `zbsbPHNPGFJYXTWQKDQp` |  |  |
| `PVBounds` | UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es) | wii | `Points`* |  | tcp+http |  |  | SN |
| `QAbounds` | UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es) | wii | `QTthis`* |  | tcp+http |  |  | SN |
| `quizmagic2ds` | Quiz Magic Academy DS2 (DS) | ds | `JGqTW6` | `2648` | tcp |  |  |  |
| `quizmagicds` | Quiz Magic Academy DS (DS) | ds | `zi1Kob` | `2123` | tcp |  |  |  |
| `r0Records` | UFC Personal Trainer - The Ultimate Fitness System (Europe) (En,Fr,De,Es,Nl) | wii | `qiData`* |  | tcp+http |  |  | SN |
| `Rabgohomewii` | Rabbids Go Home (Wii) | channel | `sngh8x` | `2541` | url | `WBCGetTGCWeightDummy`? |  |  |
| `racedriverds` | Race Driver (DS) | ds | `AJQu6F` | `1668` | tcp+http | `bQZOuKSkmYbZwhrnGLdB` |  |  |
| `ragonlineKRds` | Ragunaroku Online DS (KOR) (DS) | ds | `fhZRmu` | `2673` | tcp |  |  |  |
| `ragonlinenads` | Ragunaroku Online DS (NA) (DS) | ds | `k6p7se` | `2858` | tcp |  |  |  |
| `ragunonlineds` | Ragunaroku Online DS (DS) | ds | `DBDrfl` | `2201` | tcp |  |  |  |
| `raw2009wii` | WWE Smackdown! vs RAW 2009 (Wii) | wii | `hCcmdR` | `2004` | tcp+http | `ofEGUTbelJsmRYKoiRoS` |  |  |
| `raymanrr2wii` | Rayman Raving Rabbids 2 (Wii) | wii | `Dd8tS2` | `1796` | tcp+http | `BbqGivsLyWnthfNvWkry` |  |  |
| `raymanRR3wii` | Rayman Raving Rabbids 3 (Wii) | wii | `QDgvIN` | `2206` | tcp+http | `amxhYQVZMrSnQNWGhIRF` |  |  |
| `rdgridds` | Race Driver: Grid (DS) | ds | `81TpiD` | `1965` | tcp+http | `IAnDeMPoBWYHXZFJgBtU` |  |  |
| `redcards` | FIFA Soccer 11 (USA) (En,Fr,Es) | wii | `Pspeed`* |  | url |  |  | SN |
| `redline` | Redline | wii wiiware | `2J5aV2` | `25` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `reloadeuwii` | Reload (Wii) | wii | `Tk8lxo` |  | tcp+http | `fjeNhcIjQGpHvJSQXnxv` |  |  |
| `reloadtdwii` | Reload: Target Down (Wii) | wii | `0Pto9s` |  | tcp+http | `ywfQxWpBlFPvFLBZqbex` |  |  |
| `resevildrkwii` | Resident Evil: The Darkside Chronicles (Wii) | wii | `qBhaV0` | `2731` | tcp+http | `mWqofKfRBTPoXHrvQnvl` |  |  |
| `rfactory2ds` | Rune Factory 2 (DS) | ds | `lo8Vq8` | `1809` | tcp |  |  |  |
| `rfactory3ds` | Rune Factory 3 (DS) | ds | `JpHDcA` | `2625` | tcp+http | `xJcwnlxkANRhOCnApxKt` |  |  |
| `rfactoryEUds` | Rune Factory: A Fantasy Harverst Moon (EU) (DS) | ds | `CK8ylc` | `1990` | tcp |  |  |  |
| `rfactoryKRds` | Rune Factory: A Fantasy Harverst Moon (KOR) (DS) | ds | `dBJ0km` | `2552` | tcp |  |  |  |
| `RKMvalleyds` | River King: Mystic Valley (DS) | ds | `3lwaZW` | `1792` | tcp |  |  |  |
| `rman2blkredds` | Ryusei no Rockman 3: Black Ace / Red Joker (JP) (DS) | ds | `c2ZOsn` | `2254` | tcp |  |  |  |
| `rockmanBSDds` | Rockman 2 - Berserk: Shinobi / Dinosaur (DS) | ds | `bNM3ah` | `1838` | tcp |  |  |  |
| `rockmanwds` | Rockman WAVES (DS) | ds | `sdJvVk` | `1368` | tcp |  |  |  |
| `rpgtkoolds` | RPG Tsukuru DS+ - Create the New World (DS) | ds | `GJPRBX` |  | tcp |  |  |  |
| `rpgtkooldsi` | RPG tkool DS (DSi) | ds | `NaGK7x` | `2899` | tcp |  |  |  |
| `rtlwspor11wii` | RTL Winter Sports 2011 (Wii) | wii | `lGM9Xg` |  | tcp |  |  |  |
| `rtlwsportswii` | RTL Winter Sports 2010 (Wii) | wii | `flKPhR` | `2690` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `rubikguidewii` | Rubik's Puzzle World: Guide (WiiWare) | wiiware | `nTLw4A` | `2647` | tcp+http | `bnAqrDntXhCqcFmWjLbY` |  |  |
| `ruids` | UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es) | wii | `progCB`* |  | tcp+http |  |  | SN |
| `runefactoryds` | Rune Factory (DS) | ds | `dBOUMT` | `1326` | tcp |  |  |  |
| `runefantasyds` | Rune Factory: A Fantasy Harvest Moon (DS) | ds | `58Ae2N` | `1699` | tcp |  |  |  |
| `sakuraTDDds` | Sakura Taisen Dramatic Dungeon - Kimiarugatame (DS) | ds | `Kw2K7t` | `1844` | tcp |  |  |  |
| `sakwcha2010ds` | Sakatsuku DS WorldChallenge 2010 (DS) | ds | `a92bdC` | `2943` | tcp+http | `BLQAIzYFxQbwjvvzcuvi` |  |  |
| `sangotends` | Sangokushitaisen Ten (DS) | ds | `yln2Zs` | `2016` | tcp |  |  |  |
| `sballrevwii` | Spaceball: Revolution (WiiWare) | wiiware | `emMKr3` | `2711` | tcp+http | `XYJGQPEuLrrkbzaMrPiF` |  |  |
| `scrbnateu2ds` | Scribblenauts 2 (EU) (DS) | ds | `sHp6mA` |  | tcp |  |  |  |
| `scrbnatjp2ds` | Super Scribblenauts (Japan) | ds | `ZZPxPn`* |  | tcp |  |  | SN |
| `scrbnatot2ds` | Scribblenauts 2 (Other) (DS) | ds | `FypuGp` |  | tcp |  |  |  |
| `scribnaut2ds` | Scribblenauts 2 (DS) | ds | `17kV2E` |  | tcp |  |  |  |
| `scribnauteuds` | Scribblenauts (EU) (DS) | ds | `5aGp82` | `2716` | tcp |  |  |  |
| `scribnautjpds` | Scribblenauts (JP) (DS) | ds | `NKW4G3` |  | tcp |  |  |  |
| `scribnautsds` | Scribblenauts (DS) | ds | `d4dJKr` | `2651` | tcp |  |  |  |
| `sdamigowii` | Samba de Amigo (Wii) | wii | `gLq68v` | `1961` | tcp+http | `FehFxptqINABGynzYwXe` |  |  |
| `seafarmwii` | Seafarm (WiiWare) | wiiware | `tNQRr7` | `2661` | tcp+http | `cvLKQVXBRzjKcnHSfuyJ` |  |  |
| `segaracingds` | Sega Superstars Racing (DS) | ds | `HQKW0J` | `2392` | tcp+http | `LEqeqDIqiBwkqTlWZunp` |  |  |
| `segaracingwii` | Sega Superstars Racing (Wii) | wii | `4ue8Ke` | `2393` | tcp+http | `NiTImzYOBRlSrVobxcjX` |  |  |
| `sekainodokods` | Sekai no Dokodemo Shaberu! DS Oryori Navi (DS) | ds | `cS9uS9` | `2070` | tcp+http | `xUWwhTYBktJgQRtpCNTt` |  |  |
| `sengo3wii` | Sengokumuso 3 | wii | `Esqv7G` | `2820` | tcp | `CUIEditLoadingMarker`? |  |  |
| `sengo3wiijp` | Sengoku Musou3 Moushoden | wii | `w2ZVnz` |  | tcp+http | `MEOvZUBCFlELMzZBHquc` |  |  |
| `shikagariwii` | Shikagari (Wii) | wiiware | `IrKIwG` | `2740` | tcp+http | `fqkHdSktBRHiNCWWreTa` |  |  |
| `shirends2ds` | Fushigi no Dungeon: Furai no Shiren DS2 (DS) | ds | `T5gnTX` | `2010` | tcp |  |  |  |
| `shirenUSEUds` | Mysterious Dungeon: Shiren the Wanderer DS (US-EU) (DS) | ds | `bo4NTp` | `1776` | tcp |  |  |  |
| `shogiwii` | Shogi (Wii) (WiiWare) | wiiware | `AtQf1n` | `2244` | tcp |  |  |  |
| `siextremeds` | Space Invaders Extreme | ds | `69EvKG` | `1929` | tcp+http | `uLMfvFbXXwPGZTFuoDmd` |  |  |
| `simcitywii` | SimCity Creator (Wii) | wii | `tLpVr1` | `2026` | tcp+http | `vYOcqtNvyfdsIWAvmMof` |  |  |
| `simplejudowii` | Simple The Ju-Do (WiiWare) | wiiware | `t4wmAP` | `2543` | tcp+http | `QjuIcKdxXcoYlMFXgvvj` |  |  |
| `simsflyerswii` | MySims Flyers (Wii) | wii | `d5wfc2` | `2698` | tcp+http | `tmjiAPIISdHKdFcommgY` |  |  |
| `simspartywii` | MySims Party (Wii) | wii | `fZ3lCM` | `2106` | tcp+http | `xOUrRpQVWWQnFCSNbjgd` |  |  |
| `simsraceEUds` | MySims Racing DS (EU) (DS) | ds | `HmxBFc` | `2591` | tcp |  |  |  |
| `simsraceJPNds` | MySims Racing DS (JPN) (DS) | ds | `fN26Ba` | `2593` | tcp |  |  |  |
| `simsracingds` | MySims Racing DS (DS) | ds | `iRs4Ck` | `2454` | tcp |  |  |  |
| `sinpun2NAwii` | Sin & Punishment 2 NA (Wii) | wii | `cVXGtt` | `2960` | tcp+http | `OWPdwNyNBKtnppTIHXxt` |  |  |
| `sinpunish2wii` | Sin & Punishment 2 (Wii) | wii | `B2Tcgk` | `2797` | tcp+http | `RZbSwJZPTMbMkviIohEd` |  |  |
| `skateitds` | Skate It (DS) | ds | `eOpDft` | `2331` | tcp+http | `iNLWojQpJwYDyCYZagKl` |  |  |
| `slclothingds` | Style Lab: Clothing (DS) | ds | `uab2ul` | `3110` | tcp |  | url |  |
| `smashbrosxwii` | Dairantou Smash Brothers X (Wii) | wii | `3AxIg4` | `1658` | tcp | `SeBQcoBRMEYxbDhcvtAQ` | url |  |
| `sneezieswiiw` | Sneezies (WiiWare) | wiiware | `mIvWS5` |  | tcp+http | `eWjgGVeZcbOnGuMKSyDb` |  |  |
| `snightxds` | Summon Night X (DS) | ds | `sJZwCL` | `2338` | tcp |  |  |  |
| `soccerjamds` | Soccer Jam (DS) | ds | `vTgXza` | `1940` | tcp |  |  |  |
| `socelevends` | World Soccer Winning Eleven DS (DS) | ds | `IwZXVX` | `1402` | tcp |  |  |  |
| `sonic2010ds` | SONIC 2010 (DS) | ds | `63ckbN` |  | tcp+http | `MwxAHIdGgVQhtNioGGZd` |  |  |
| `sonic2010wii` | SONIC 2010 (Wii) | wii | `JfXyGi` | `2979` | tcp+http | `WnhdjlwijGeWYQcPNoLb` |  |  |
| `sonicbkwii` | Sonic and the Black Knight (Wii) | wii | `1SWPIm` | `2304` | tcp+http | `YEGqmDLKPKLFGIAREFSY` |  |  |
| `sonicdlwii` | Sonic DL (WiiWare) | wiiware | `DkJwkG` | `2800` | tcp+http | `AjvjvnZGBuBaehGRejFP` |  |  |
| `sonicrkords` | Sonic Rush Adventure (KOR) (DS) | ds | `PrnrAp` | `2583` | tcp+http | `gJNYBYFiNayChUKxvzrp` |  |  |
| `sonicrushads` | Sonic Rush Adventure (DS) | ds | `so70kL` | `1697` | tcp+http | `GJAUDfkWhyXycROchNeD` |  |  |
| `spaceremixds` | Space Invaders Extreme Remix (DS) | ds | `Gs1FlI` | `2457` | tcp+http | `VpfVoIEMDleJGMnMggPG` |  |  |
| `spades` | Hasbro's Spades | ds dsiware | `YvPBIM` | `128` |  | `HTMLDirectoryElement`? |  |  |
| `spbobbleds` | Space Puzzle Bobble (DS) | ds | `OFA2iI` | `2341` | tcp |  |  |  |
| `spectro2wii` | Spectrobes 2 (Wii) | wii | `KgKm2x` | `2497` | tcp | `WBCGetTGCWeightDummy`? | url |  |
| `spectrobes2ds` | Kaseki Choshinka Spectrobes 2 (DS) | ds | `uBRc5a` | `1956` | tcp |  |  |  |
| `spinvgewii` | Space Invaders: Get Even (WiiWare) | wiiware | `qbD03S` | `2224` | tcp+http | `cvvcNlLygIfAvKyzfPYb` |  |  |
| `sporearenads` | Spore Hero Arena (DS) | ds | `mhxKle` | `2628` | tcp |  |  |  |
| `sporeds` | Spore (DS) | ds | `5kq9Pf` | `1777` | tcp |  |  |  |
| `sptouzokuds` | Steel Princess Touzoku Koujyo (DS) | ds | `4TxC2h` | `1876` | tcp |  |  |  |
| `sshafricawii` | Super Slam Hunting: Africa (NA) (Wii) | wii | `9FVEkx` |  | tcp+http | `ybHXJMRzhKqzEaYrQXBV` |  |  |
| `sshalaskawii` | Remington Super Slam Hunting - Alaska (Wii) | wii | `EtP1aw` |  | tcp+http | `iXEyRUDXqwqEuImqzMBI` |  |  |
| `ssmahjongwii` | Simple Series: The Mah-Jong (WiiWare) | wiiware | `r0AyOn` | `2423` | tcp+http | `DbBbbfsMHFzpXEmjyfoe` |  |  |
| `ssoldierrwii` | Star Soldier R (WiiWare) | wiiware | `4w5JoH` | `1993` | tcp+http | `RnSDTCGaTYcyEbkNjaXy` |  |  |
| `starfoxds` | Starfox DS (DS) | ds | `RR7XGH` | `1367` | tcp |  |  |  |
| `stlprincessds` | Steal Princess (DS) | ds | `M1LDrU` | `2204` | tcp |  |  |  |
| `stranglehold` | Stranglehold | wii | `vocals`* |  | tcp | `DLCDownloadSongAsync`? |  | S |
| `suitelifeds` | Suite Life of Zack & Cody: Circle of Spies (DS) | ds | `q3Vrvd` | `1804` | tcp | `ConditionNPCIsActive`? |  |  |
| `suitelifeEUds` | Suite Life of Zack & Cody: Circle of Spies (EU) (DS) | ds | `7AyK8d` | `1831` | tcp | `ConditionNPCIsActive`? |  |  |
| `suparobods` | Suparobo Gakuen (DS) | ds | `fJgMKq` | `2589` | tcp |  |  |  |
| `Superslamhapc` | Super Slam Hunting PC | wii | `g5idbh` |  | tcp+http |  |  |  |
| `supsf2wii` | Super Street Fighter II - The New Challengers (Wii) | vc | `G8pxAo` |  | tcp | `ARCGetStartAddrInMem`? |  |  |
| `surfsupds` | Surf's Up (DS) | ds | `vTS4gO` | `1559` | tcp+http | `DwZkkDKCWbBYaUjjAQUw` |  |  |
| `surkatamarwii` | Surinukeru Katamari (WiiWare) | wiiware | `TgGSxT` | `2897` | tcp+http | `qlAJXyxCKHhnwlkwMynH` |  |  |
| `swsnow2wii` | Shaun White Snowboarding 2 (Wii) | wii | `2cPMrL` | `2650` | tcp+http | `rKLxOYQemzaaFgTHjTwz` |  |  |
| `swtakoronwii` | Shall we Takoron (Wii) | wii | `xvf3KV` | `1688` | tcp |  |  |  |
| `syachi2ds` | syachi 2 (DS) | ds | `tXH2sN` | `2911` | tcp | `HZEdGCzcGGLvguqUEKQN` | url |  |
| `tablegamestds` | Table Game Stadium (D3-Yuki) (Wii) | wii | `Tk2MJq` | `2216` | tcp+http | `pYAMfRnxLZloturpYTWU` |  |  |
| `taisends` | Sangokushi Taisen DS (DS) | ds | `SNyrMR` | `1371` | tcp |  |  |  |
| `takameijinwii` | Takahashi Meijin no Boukenshima (WiiWare) | wiiware | `mgiHxl` | `2377` | tcp+http | `qQxOarHKOQbIUPyIqTMc` |  |  |
| `takoronKRwii` | Takoron (KOR) (Wii) | wii | `N5yalP` | `2319` | tcp |  |  |  |
| `takoronUSwii` | Takoron (US) (Wii) | wii | `3hzhvW` | `1806` | tcp |  |  |  |
| `talesofgrawii` | Tales of Graces (Wii) | wii | `WEp7vX` | `2778` | tcp+http | `buUqKYPLhLVWsLkRSXrS` |  |  |
| `tankbeat2ds` | Tank Beat 2 (DS) | ds | `aAbi3S` | `1709` | tcp |  |  |  |
| `tankbeatds` | Tank Beat (JPN) (DS) | ds | `LxDL6t` | `1445` | tcp |  |  |  |
| `tarlawdartwii` | Target Toss Pro: Lawn Darts (Wii) | wiiware | `uu6z8k` |  | tcp+http | `pYWZEKZTwUaKHsfkIPfM` |  |  |
| `tataitemogwii` | Tataite! Mogumon US/EU (WiiWare) | wiiware | `qND9s1` | `2769` | tcp+http | `uQebKcWvYfwShRAdQpWO` |  |  |
| `tatvscapwii` | Tatsunoko vs. Capcom Ultimate All Stars (Wii) | wii | `eJMWz4` | `2688` | tcp+http | `QFFeWypIFepXgAhZxeNy` |  |  |
| `tcounterwii` | Tecmo Counter | wiiware | `HzKrFV` | `2488` | tcp+http | `OLxvVbiijJdLSCnptPJY` |  |  |
| `tecmoblkickds` | Tecmo Bowl Kickoff (DS) | ds | `wdh5FE` | `2198` | tcp+http | `hFxxuiLWXotLGTzwygcD` |  |  |
| `tenchuds` | Tenchu (DS) | ds | `dfOICS` | `1322` | tcp |  |  |  |
| `test1` | test1 | wii | `ThAO8k` | `2809` | tcp | `OnSystemActorStateUL`? |  |  |
| `tetpartywii` | Tetris Party (WiiWare) | wii wiiware | `IZyry6` | `2104` | tcp+http | `SKjyoROMVpioSxfYwvMX` |  |  |
| `tetrisdeluxds` | Tetris Party Deluxe (DSiWare) | ds dsiware | `LEtvxd` | `2915` | tcp+http | `LnCZesWGzzZVyryjlsaD` |  |  |
| `tetrisds` | Tetris DS (DS) | ds | `JJlSi8` | `1327` | tcp | `Wo3vqrDoL56sAdveYeC1` |  |  |
| `texasholdwii` | Texas Hold'em Tournament (WiiWare) | wiiware | `PEsKhp` | `2379` | tcp+http | `OmChlBKhPLPWMAsQJniy` |  |  |
| `texCds` | Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl) | wii | `texCds`* |  |  |  |  | SN |
| `tgmasterds` | Table Game Master DS (DS) | ds | `cHgbU3` | `1567` | tcp+http | `FASOReWqHjIYBqHESKZX` |  |  |
| `tgstadiumwii` | Table Game Stadium (Wii) | wii | `w1pKbR` | `1780` | tcp+http | `zGLmKavjeVLWDiSnWyQV` |  |  |
| `thawds` | Tony Hawks American Wasteland (DS) | ds | `t4Vc7x` | `1258` | tcp |  |  |  |
| `thdhilljamds` | Tony Hawk's Downhill Jam (DS) | ds | `6gJBca` | `1424` | tcp |  |  |  |
| `thecombatwii` | SIMPLE Wii Series Vol.6 THE Minna de Waiwai Combat (Wii) | wii | `VM5pGy` | `1978` | tcp |  |  |  |
| `theracewii` | The Race (Wii) | wii | `6JbTWP` | `1708` | tcp+http | `OLnVuXppbySjRQmgsOBN` |  |  |
| `thesactionwii` | The Shooting Action (Wii) | wii | `zKsfNR` | `1874` | tcp+http | `iQnUcVgFEFreqwUNsqlo` |  |  |
| `thetsuriwii` | The Tsuri (Wii) | wii | `LhtR3d` | `1707` | tcp+http | `TTeqiDUuQBsOpurPzjJV` |  |  |
| `THPGds` | Tony Hawks Proving Ground (DS) | ds | `oucE6T` | `1839` | tcp |  |  |  |
| `TitleIds` | Nintendo 3DS Transfer Tool (Australia) (System) | dsiware | `Points`* |  |  |  |  | SN |
| `tmntsmashwii` | TMNT Smash Up (Wii) | wii | `IXIdNe` | `2542` | tcp | `OnSystemActorStateUL`? |  |  |
| `tokyoparkwii` | Tokyo Friend Park II Wii (Wii) | wii | `4Fx0VT` | `2351` | tcp+http | `XKdWtfffbhQFUiOUggCx` |  |  |
| `tomenasawii` | Tomenasanner (WiiWare) | wiiware | `r15HmN` | `2691` | tcp+http | `YWqZthOCAdfVZKazibgM` |  |  |
| `tonosmahds` | Tongari Boushi to Oshare na Mahou Tsukai (DS) | ds | `vIvfwX` |  | tcp |  |  |  |
| `topanglerwii` | Top Angler (Wii) | wii | `2SbZew` | `1610` | tcp |  |  |  |
| `topspin3euds` | Top Spin 3 (EU) (DS) | ds | `ETgvzA` | `2024` |  | `CTrainingPartTVTrack`? |  |  |
| `toribashwii` | Toribash (WiiWare) | wiiware | `3wygG8` | `2186` | tcp+http | `auVMwUbiYDNnpvQLfrLI` |  |  |
| `tothrainbowds` | TOTH Rainbow Trail of Light (DS) | ds | `lA7Urd` | `1429` | tcp |  |  |  |
| `touchmast4dsi` | TouchMaster 4: Megatouch Edition (DSi) | ds | `TGJei2` |  | tcp+http | `WshHovJkGouinxUGFIdy` |  |  |
| `touchpanicds` | Touch Panic (DS) | ds | `zHToa5` | `1353` | tcp |  |  |  |
| `trackfieldds` | International Track & Field (DS) | ds | `zC5kgT` | `1790` | tcp |  |  |  |
| `trackmania2ds` | Trackmania DS 2 (DS) | ds | `iaukpU` | `2949` | tcp+http | `yGBOqknxBnHwdwvFannL` |  |  |
| `treasurewldds` | Treasure World (DS) | ds | `cKei7w` | `2629` | tcp | `TradingTradeFoundLAN`? |  |  |
| `trkmaniawii` | Trackmania (Wii) | wii | `9mdZHR` | `2793` | tcp+http | `TawZhkNAWdyvETbQXNCo` | url |  |
| `tsurimasterds` | Mezase!! Tsuri Master DS (DS) | ds | `BM8WEh` | `2385` | tcp+http | `eLmuLWNcNWTvIhWmlzld` |  |  |
| `tvshwking2wii` | TV Show King 2 (WiiWare) | wiiware | `pNpvGC` | `2710` | tcp+http | `BoMWVWiQmTOPFItSYqIv` |  |  |
| `twoods08ds` | Tiger Woods 08 (DS) | ds | `nNgv7v` | `1752` | tcp |  |  |  |
| `Ubounds` | Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl) | wii | `s9gMtx`* |  |  |  |  | SN |
| `ufcfitwii` | UFC Fitness Trainer (Wii) | wii | `V9lDW2` |  | tcp+http | `jHxwbnocZHXTCahaAwsa` |  |  |
| `ultibandwii` | Ultimate Band (Wii) | wii | `F8KfNf` | `2145` | tcp+http | `qpBpnFVBCHhfpsImasiT` |  |  |
| `ultimateMKds` | Ultimate Mortal Kombat (DS) | ds | `irQTn8` | `1820` | tcp+http | `kQePpfxmQVmMTlSDUpyD` |  |  |
| `unodsi` | UNO (DSiWare) | dsiware | `w2G3ae` | `2669` | tcp+http | `WOjOBLYqTMVBZAYQJtte` |  |  |
| `unowii` | UNO (WiiWare) | wiiware | `2hUZSq` | `2630` | tcp+http | `EbMKQdTKyYVwnaJudlXm` |  |  |
| `valknightswii` | Valhalla Knights (Wii) | wii | `N5Mf0P` | `1916` | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `virtuaten4wii` | Virtua Tennis 4 (Wii) | wii | `UETpVJ` |  | tcp+http | `bHgCHnNvwtHUhIHxBKMi` |  |  |
| `vtennisacewii` | Virtua Tennis: Ace (Wii) | wii | `ptSNgI` | `2408` | tcp+http | `dgZYTJXbSPBbloZoUQFJ` |  |  |
| `Vtmethods` | Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl) | wii | `V9name`* |  |  |  |  | SN |
| `warnbriads` | Warnbria no Maho Kagaku (DS) | ds | `mmOyeL` | `2384` | tcp+http | `qfMFuPPOXySlOQHWlmGM` |  |  |
| `whammer40ktds` | Warhammer 40,000 Tactics (DS) | ds | `9Tkwd4` | `1534` | tcp+http | `DfzqshvSKEjqyCJeKdhJ` |  |  |
| `wiibombmanwii` | Wii Bomberman / WiiWare Bomberman / Bomberman Land Wii 2 (Wii) | wii wiiware | `xx7Mvb` | `1873` | tcp+http | `xwoklMpsykOcdnDKiTYF` |  |  |
| `wincircleds` | Winner's Circle (DS) | ds | `2ckCbe` | `1637` | tcp |  |  |  |
| `winters3nawii` | Winter Sports 3 NA (Wii) | wii | `TJxCoW` |  | tcp | `WBCGetTGCWeightDummy`? |  |  |
| `winterstarwii` | Winter Stars (Wii) | wii | `DyPH54` |  | tcp | `cHUDWidgetFloatValue`? |  |  |
| `winx2010ds` | Winx Club Secret Diary 2010 (DS) | ds | `JP9RGe` | `2468` | tcp |  |  |  |
| `wordjongds` | Word Jong - US (DS) | ds | `V6dC1l` | `1795` | tcp |  |  |  |
| `wordjongeuds` | Wordjong EU (DS) | ds | `3rwTkL` | `2819` | tcp |  |  |  |
| `wordjongFRds` | Word Jong - FR (DS) | ds | `XAIqLK` | `2137` | tcp |  |  |  |
| `wormsow2ds` | Worms Open Warfare 2 (DS) | ds | `PHK0dR` | `1474` | tcp+http | `oMMhvXUMeducTderDdLw` |  |  |
| `wormswiiware` | Worms (WiiWare) | wii | `nQV5pT` | `2783` | tcp+http | `vUbzrZdXuIRomhakwlXA` |  |  |
| `wrldgoowii` | World of Goo (WiiWare) | wiiware | `Nz4tSw` | `2148` | tcp+http | `yJyQPhlxyMqcyySsJHPO` |  |  |
| `WSWeleven07ds` | World Soccer Winning Eleven DS 2007 (DS) | ds | `sb2kFV` | `1824` | tcp |  |  |  |
| `wtrwarfarewii` | Water Warfare (WiiWare) | wiiware | `R3zu4t` | `2212` | tcp+http | `WaInBpAFmRdKAZrIIceJ` |  |  |
| `wwkuzushiwii` | SIMPLE THE Block Kuzushi (WiiWare) | wiiware | `8EzbpJ` | `2336` | tcp+http | `ulzKsnKENarwxbDlovGu` |  |  |
| `wwpuzzlewii` | Simple: The Number - Puzzle | wiiware | `lWG4l1` | `2337` | tcp+http | `TIJIcguLMzIishooRazm` |  |  |
| `xiicoords` | UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es) | wii | `xAdesc`* |  | tcp+http |  |  | SN |
| `yakumands` | Yakuman DS (DS) | ds | `dNte7R` | `1452` | tcp+http | `eoloYffIwkIpuGFNrBrR` |  |  |
| `yakumanwii` | Yakuman Wii (WiiWare) | dsiware wiiware | `vcBUtC` | `2000` | tcp |  |  |  |
| `yetisportswii` | Yetisports (Wii) | wii | `9kZgSg` |  | tcp+http | `rbDJehWeKqCcsMqNLDzV` |  |  |
| `yugioh5dds` | Yu-Gi-Oh 5Ds (DS) | ds | `lwG6md` | `2409` | tcp+http | `aFEbyZqljeAFjeVYETwC` |  |  |
| `yugioh5dwii` | Yu-Gi-Oh! 5D's Duel Simulator (Wii) | wii | `bTL9yI` | `2719` | tcp+http | `sCorSGuevzumGyroICCd` |  |  |
| `yugiohgx2ds` | Yu-Gi-OH! Duel Monsters GX2 (DS) | ds | `1A1iB2` | `1395` | tcp |  |  |  |
| `yugiohWC07ds` | Yu-Gi-Oh! Dual Monsters World Championship 2007 (DS) | ds | `QgkE62` | `1566` | tcp+http | `ZaychHTTBjqSVuqrovXu` |  |  |
| `yugiohwc08ds` | Yu-Gi-Oh! World Championship 2008 (DS) | ds | `X6i4ay` | `1789` | tcp+http | `mmDdlGpTpoWsUdsgmQNE` |  |  |
| `yugiohwc10ds` | Yu-Gi-Oh! World Championship 2010 (DS) | ds | `TuaRVH` | `2865` | tcp+http | `GDkNueNwdxPrkXylzPeS` |  |  |
| `yugiohwc11ds` | Yu-Gi-Oh! World Championship 2011 | ds | `7NFzQf` |  | tcp+http | `QViXPYVAxlmXCLFEzspa` |  |  |

## Sake table and field names

Every identifier the scanner found next to a Sake call in the game's code, tables and fields mixed together (tables are usually prefixed `tbl` or named like the stats they hold). The server's own table definitions are in `sake/`.

* `3texCds` (Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl)): `foreachi`, `getn`, `maxn`, `setn`, `boolean`, `userdata`, `useSkyBox`, `useTrackingCamera`, `accumulateMotion`, `stickVariables`, `gamePadToAddRemoveCharacterMap`, `VARIABLE_TYPE_INVALID`, `VARIABLE_TYPE_BOOL`, `VARIABLE_TYPE_REAL`, `testCloning`, `useSplineCompression`, `animatedSkeleton`, `MODE_ALA`, `MODE_DEPECHE`, `MODE_FURIOUS`, `FLAG_UNO`, `FLAG_ZWEI`, `TREAT_CONVEX_LIST_AS_LIST`, `TREAT_CONVEX_LIST_AS_CONVEX`, `ConvexListCollisionType`, `hkpConvexListFilter`, `hkpRayCollidableFilter`, `hkpShapeCollectionFilter`, `TtRayCstCchSim`, `hkpSimpleWorldRayCaster`, `hkpBroadPhaseCastCollector`, `hkpWorldLinearCaster`, `TtRayCstCached`, `dhkpWorldRayCaster`, `LhkpFlagCdBodyPairCollector`, `m_output`, `hkpKdTreeCollidableRaycaster`, `hkKdTreeCastCollector`, `concat`, `sortOn`, `unshift`, `valueOf`, `tpInputSystem`, `statusUser`, `pFormat`, `args`, `pPreface`, `Limportance`, `apFormat`, `filterssz`, `filterCount`, `FnumFilters`, `Ydone`, `lnumBytes`, `rows`, `cols`, `filters`, `tconcat`, `sort_comp`, `auxsort`, `tinsert`, `tremove`
* `8Coords` (Deadly Creatures (USA) (En,Fr,Es)): `TREAT_CONVEX_LIST_AS_LIST`, `TREAT_CONVEX_LIST_AS_CONVEX`, `ConvexListCollisionType`, `hkpConvexListFilter`, `hkpRayCollidableFilter`, `hkpShapeCollectionFilter`, `TtRayCstCchSim`, `hkpSimpleWorldRayCaster`, `hkpBroadPhaseCastCollector`, `TtRayCstCached`, `hkpWorldRayCaster`, `concat`, `sortOn`, `unshift`, `valueOf`, `hwidth`
* `8texCds` (Deadly Creatures (USA) (En,Fr,Es)): `TREAT_CONVEX_LIST_AS_LIST`, `TREAT_CONVEX_LIST_AS_CONVEX`, `ConvexListCollisionType`, `hkpConvexListFilter`, `hkpRayCollidableFilter`, `hkpShapeCollectionFilter`, `TtRayCstCchSim`, `hkpSimpleWorldRayCaster`, `hkpBroadPhaseCastCollector`, `TtRayCstCached`, `hkpWorldRayCaster`, `concat`, `sortOn`, `unshift`, `valueOf`, `hwidth`
* `9B7records` (UFC Personal Trainer - The Ultimate Fitness System (Europe) (En,Fr,De,Es,Nl)): `concat`, `sortOn`, `unshift`, `valueOf`, `blurX`, `ttoplist`, `friends`, `DWCRnkGetParam_order`, `DWCRnkGetParam_toplist`, `DWCRnkGetParam_nearby`, `DWCRnkGetParam_friends`, `lfriends`, `DWCstAccFriendData`, `flags`, `login_id`, `utzmax`, `collFilterLayer`, `Jfrom`, `pcollector`, `hkCastPos`, `Finput`, `filters`, `xthis`, `pmovieDef`, `pdefImpl`, `rfilter`, `cols`, `FontSizeRamp`, `a_descaled`, `modelProto`, `packedFilterLayer`, `Vkendpoint`, `hitIt`, `nearDist`, `farDist`, `minDistance`, `allHits`, `hkMonitorStream`, `m_start`, `m_end`, `m_capacity`, `Jplyrpos`, `Sthis`, `yparam`, `motionType`, `angularVelocity`, `linearVelocity`, `oldCenterOfMass`, `physicsBody`, `Nthis`, `aphysicsBody`, `tcenterOfMassBeforeSwap`, `Finit`
* `ac130` (AC-130: Operation Devastation): `aligny`, `horzalign`, `vertalign`, `hidewhendead`, `hidewheninmenu`, `fontstyle3d`, `font3duseglowcolor`, `glowcolor`, `materialIndex`, `scaleStartTime`, `scaleTime`, `fromWidth`, `fromHeight`, `offscreenMaterialIdx`, `fadeTime`, `alignScreen`, `alignOrg`, `fontScale`
* `avatar` (Avatar): `honors`, `imagefile`, `animIndex`, `stats`, `stat`, `dxdAvatarURL`, `assetRootURL`, `lbGetTopURL`, `lbGetUserURL`, `generalid`, `requestURL`, `submitURL`, `statsSetURL`
* `bandbrosds` (Daiggaso! Band Brothers DX (DS)): `stat`, `AXBJ`, `is_lyric`, `serialid`, `filestore`, `bbdx_info`, `song_name`, `artist_name`, `bbdx_player`, `bbdx_scores`, `bbdx_search`, `jasrac_code`, `creator_name`, `bbdx_info_debug`, `gscxdJiVvL2qKTYQ`, `bbdx_search_debug`, `bbdx_scores_debug`, `bbdx_player_debug`, `AlreadyRated`, `NintendoDS`, `Qgfff`, `NintendoL`, `YYZcddeeff`, `Nintendo`
* `bandbrosEUds` (Daiggaso! Band Brothers DX (EU) (DS)): `UXBP`, `stat`, `serialid`, `is_lyric`, `bbdx_info`, `song_name`, `song_code`, `filestore`, `bbdx_player`, `bbdx_scores`, `bbdx_search`, `artist_name`, `creator_name`, `country_code`, `bbdx_info_debug`, `TRecmznXGikyAVHM`, `bbdx_player_debug`, `bbdx_scores_debug`, `bbdx_search_debug`, `AlreadyRated`, `NintendoDS`, `Qgfff`, `YYZcddeeff`
* `blurds` (Blur (DS)): `AlreadyRated`, `concat`, `foreach`, `foreachi`, `getn`, `setn`, `boolean`, `userdata`, `BestScore`, `Challenges`, `GlobalFans`, `PlayerName`, `FanScore`, `FileId`, `BlurIdol`, `GlobalRank`, `DownloadingTables`, `YourRankTitle`, `ScoreError`, `ChallengeUnplayed`, `SelectToViewReplay`, `HeadingRank`, `HeadingPlayerRank`, `HeadingPlayer`, `HeadingScore`, `GlobalRankPrefix`
* `carnivalkwii` (Carnival King (WiiWare)): `foreach`, `getn`, `maxn`, `setn`, `boolean`
* `Cfields` (UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es)): `concat`, `sortOn`, `unshift`, `valueOf`, `blurX`, `toplist`, `friends`, `DWCRnkGetParam_order`, `DWCRnkGetParam_toplist`, `DWCRnkGetParam_nearby`, `DWCRnkGetParam_friends`, `DWCstAccFriendData`, `fflags`, `utzmax`, `collFilterLayer`, `Jfrom`, `pcollector`, `hkCastPos`, `Finput`, `filters`, `xthis`, `pmovieDef`, `pdefImpl`, `rfilter`, `cols`, `FontSizeRamp`, `a_descaled`, `modelProto`, `packedFilterLayer`, `endpoint`, `hitIt`, `nearDist`, `farDist`, `minDistance`, `allHits`, `hkMonitorStream`, `aplyrpos`, `upasset`, `jthis`, `motionType`, `angularVelocity`, `linearVelocity`, `oldCenterOfMass`, `ethis`, `xphysicsBody`, `centerOfMassBeforeSwap`, `JentCount`
* `cod5wii` (Call of Duty 5 (Wii)): `aligny`, `horzalign`, `vertalign`, `hidewhendead`, `hidewheninmenu`, `fontstyle3d`, `font3duseglowcolor`, `glowcolor`, `LOCALIZEDSTRINGINDEXBITS`, `scaleStartTime`, `scaleTime`, `fromWidth`, `fromHeight`, `offscreenMaterialIdx`, `materialIndex`, `fadeTime`, `alignScreen`, `alignOrg`, `fontScale`, `MSG_FIELD_FONTSCALE`
* `Coords` (Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl)): `foreachi`, `getn`, `maxn`, `setn`, `boolean`, `userdata`, `useSkyBox`, `useTrackingCamera`, `accumulateMotion`, `stickVariables`, `gamePadToAddRemoveCharacterMap`, `VARIABLE_TYPE_INVALID`, `VARIABLE_TYPE_BOOL`, `VARIABLE_TYPE_REAL`, `testCloning`, `useSplineCompression`, `animatedSkeleton`, `MODE_ALA`, `MODE_DEPECHE`, `MODE_FURIOUS`, `FLAG_UNO`, `FLAG_ZWEI`, `TREAT_CONVEX_LIST_AS_LIST`, `TREAT_CONVEX_LIST_AS_CONVEX`, `ConvexListCollisionType`, `hkpConvexListFilter`, `hkpRayCollidableFilter`, `hkpShapeCollectionFilter`, `TtRayCstCchSim`, `hkpSimpleWorldRayCaster`, `hkpBroadPhaseCastCollector`, `hkpWorldLinearCaster`, `TtRayCstCached`, `dhkpWorldRayCaster`, `LhkpFlagCdBodyPairCollector`, `m_output`, `hkpKdTreeCollidableRaycaster`, `hkKdTreeCastCollector`, `concat`, `sortOn`, `unshift`, `valueOf`, `tpInputSystem`, `statusUser`, `pFormat`, `args`, `pPreface`, `Limportance`, `apFormat`, `filterssz`, `filterCount`, `FnumFilters`, `Ydone`, `lnumBytes`, `rows`, `cols`, `filters`, `tconcat`, `sort_comp`, `auxsort`, `tinsert`, `tremove`
* `coords` (Nintendo DSi Shop (USA) (En,Fr,Es) (System)): `setUTCMonth`, `setUTCSeconds`, `setYear`, `sqrt`, `stacktrace`, `stylesheet`, `images`, `quotes`, `onLine`, `vAlign`, `posTop`, `noWrap`
* `cpenguin2wii` (Club Penguin 2 (Wii)): `tofloat`, `tolower`
* `Decathletesds` (Decathletes (DS)): `depthWrite`, `textureStage`, `uScroll`, `vScroll`
* `dental2ds` (dental2 (DS)): `rev1_bp`, `rev5_bp`, `rev4_bp`, `rev3_bp`, `rev2_bp`, `rev3_rank`, `rev3_name`, `rev4_name`, `rev3_arm_id`, `rev5_leg_pt`, `rev3_leg_pt`, `rev4_arm_id`, `player_name`, `rev4_leg_id`, `rev4_arm_pt`, `update_time`, `rev1_leg_id`, `rev4_leg_pt`, `rev2_arm_id`, `rev1_leg_pt`, `rev1_after_id`, `rev4_after_id`, `rev1_after_pt`, `rev4_after_pt`, `rev2_after_id`, `rev2_after_pt`, `tbl_main`, `AlreadyRated`
* `draculagolds` (Akumajou Dracula: Gallery of Labyrinth (DS)): `ARMI`, `VENDERE`, `SPECCHIO`, `FERRO`, `TESCHIO`, `SICARIA`, `ARMATURA`, `DIAVOLESSA`, `GLIG`, `PIETRA`, `VIAGGIO`, `OGGETTO`
* `dwctest` (DWC NintendoTest App): `rev1_bp`, `rev5_bp`, `rev4_bp`, `rev3_bp`, `rev2_bp`, `rev3_rank`, `rev3_name`, `rev4_name`, `rev3_arm_id`, `rev5_leg_pt`, `rev3_leg_pt`, `rev4_arm_id`, `player_name`, `rev4_leg_id`, `rev4_arm_pt`, `update_time`, `rev1_leg_id`, `rev4_leg_pt`, `rev2_arm_id`, `rev1_leg_pt`, `rev1_after_id`, `rev4_after_id`, `rev1_after_pt`, `rev4_after_pt`, `rev2_after_id`, `rev2_after_pt`, `tbl_main`, `AlreadyRated`
* `elements` (Elements): `setUTCMonth`, `setUTCSeconds`, `setYear`, `sqrt`, `substr`, `eventPhase`, `expandEntityReferences`, `fgColor`, `filename`, `firstChild`, `fontFamily`, `fontSize`, `fontSizeAdjust`
* `ExclusionIds` (EA Sports Active 2 - Personal Trainer (USA) (En,Fr,Es)): `FIXEDIMAGE`, `PROMO`, `DESC`, `NUMROW`, `foreachi`, `getn`, `maxn`, `setn`, `nodeName`, `parentNode`, `previousSibling`, `NodeName`, `sortOn`, `unshift`, `toString`, `concat`
* `fffffffffffffffffffff` (Godfather, The - Blackhand Edition (Europe)): `setUTCMinutes`, `setUTCMonth`, `setUTCSeconds`, `setYear`, `sortOn`, `sqrt`, `unshift`, `toString`, `concat`
* `furaishi3wii` (Furai no Shiren 3 Karakuri Yashiki no Nemuri Hime (Wii)): `rescueCheck`, `rescueReceive`, `rescueRegist`, `rescueEntry`, `rescueList`, `rescueComplete`
* `fushigidun5ds` (Fushigi no Dungeon Furai no Shiren 5 Fortune): `rescueNo`, `friendCode`, `rescueUserId`
* `fushigidunds` (Fushigi no Dungeon Furai no Shiren 4 Kami no Me to Akama no Heso (DS)): `rescueNo`, `friendCode`, `rescueUserId`
* `gauntletds` (Gauntlet (DS)): `maxn`, `setn`, `getn`, `concat`, `foreach`, `foreachi`
* `getAds` (Tiger Woods PGA Tour 11 (USA)): `concat`, `unshift`, `sortOn`, `maxChars`, `FIXEDIMAGE`, `PROMO`, `DESC`, `SYMS`, `CHAN`, `SEQN`, `nodeName`, `parentNode`, `previousSibling`, `NodeName`, `toString`
* `girlsds` (Girls (DS)): `world_00_glory`, `world_02_glory`, `world_08_contest`, `NewShop`, `shop_name`, `opne_flag`, `owner_name`, `NewMannequin`, `last_modified`, `mannequin_1_id`, `mannequin_2_id`, `mannequin_3_id`, `mannequin_1_color`, `mannequin_2_color`, `mannequin_3_color`, `mannequin_3_costume`, `mannequin_1_costume`, `mannequin_2_costume`, `girlsds`, `hKe82J`, `AZLJ`, `GkESmANg4hvieM6p`, `AlreadyRated`
* `girlskoreads` (Girls_Korea (DS)): `world_00_glory`, `world_02_glory`, `world_08_contest`, `ShopBg`, `ShopName`, `OpenFlag`, `OwnerFace`, `OwnerName`, `LastModified`, `LeftMannequinID`, `DisplayOwnerFlag`, `RightMannequinID`, `CenterMannequinID`, `LeftMannequinColor`, `RightMannequinCostume`, `CenterMannequinCostume`, `girlskoreads`, `QiFGmi`, `AZLK`, `AlreadyRated`
* `gokuidsi` (Gokui (DSiWare)): `warp_eff`, `menu_button`, `menu_icon`, `wait_icon`, `msg_window`, `topscore`, `gametype`, `shot_a`, `wifi_icon`, `SRVR`, `CLNT`, `NintendoDS`, `AlreadyRated`, `playfile`
* `guinnesswrds` (Guinness World Records: The Video Game (DS)): `OwnerName`, `ProfileNames`, `GameID`, `AvatarParts`, `AvatarModel`, `AvatarName`, `DateTimeSet`, `RecordTable`, `AlreadyRated`
* `guinnesswrwii` (Guinness World Records: The Video Game (Wii)): `OwnerName`, `ProfileNames`, `AvatarParts`, `AvatarModel`, `AvatarName`, `DateTimeSet`, `RecordTable`, `GameID`, `x0oPvh`, `PAUSED`
* `heroeswii` (Heroes (Wii)): `foreach`, `getn`, `maxn`, `setn`, `boolean`
* `Hfields` (Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl)): `foreachi`, `getn`, `maxn`, `setn`, `boolean`, `userdata`, `useSkyBox`, `useTrackingCamera`, `accumulateMotion`, `stickVariables`, `gamePadToAddRemoveCharacterMap`, `VARIABLE_TYPE_INVALID`, `VARIABLE_TYPE_BOOL`, `VARIABLE_TYPE_REAL`, `testCloning`, `useSplineCompression`, `animatedSkeleton`, `MODE_ALA`, `MODE_DEPECHE`, `MODE_FURIOUS`, `FLAG_UNO`, `FLAG_ZWEI`, `TREAT_CONVEX_LIST_AS_LIST`, `TREAT_CONVEX_LIST_AS_CONVEX`, `ConvexListCollisionType`, `hkpConvexListFilter`, `hkpRayCollidableFilter`, `hkpShapeCollectionFilter`, `TtRayCstCchSim`, `hkpSimpleWorldRayCaster`, `hkpBroadPhaseCastCollector`, `hkpWorldLinearCaster`, `TtRayCstCached`, `dhkpWorldRayCaster`, `LhkpFlagCdBodyPairCollector`, `m_output`, `hkpKdTreeCollidableRaycaster`, `hkKdTreeCastCollector`, `concat`, `sortOn`, `unshift`, `valueOf`, `tpInputSystem`, `statusUser`, `pFormat`, `args`, `pPreface`, `Limportance`, `apFormat`, `filterssz`, `filterCount`, `FnumFilters`, `Ydone`, `lnumBytes`, `rows`, `cols`, `filters`, `tconcat`, `sort_comp`, `auxsort`, `tinsert`, `tremove`
* `hoopworldwii` (Hoopworld (Wii)): `concat`, `sortOn`, `unshift`, `valueOf`, `setRGB`
* `imagineartds` (Imagine: Artist (DS)): `AlreadyRated`, `stats`, `ds_hash_key`, `percent_story_mode_completed`, `time_story_mode`, `time_free_draw_mode`, `DWCWorkMem`, `DWCAlloc`
* `imaginejdds` (Imagine: Jewelry Designer (DS)): `boutique_color_theme_id`, `stats`, `current_level`, `number_star_customers_served`, `number_regular_customers_served`, `number_customers_encountered`, `unlocks_bitmask`, `ds_hash_key`, `unlocks`, `AlreadyRated`, `NintendoDS`
* `inazumawii` (Inazuma Eleven GO Strikers 2013 (Wii)): `tblEN_Big`, `pNgTbl`, `pKeybordTbl`, `nKeybordTbl`, `lotOffset`, `pSwitchFont`, `switwkey_lotIndex`
* `jbond08wii` (James Bond 2008 (Wii)): `concat`, `sortOn`, `toString`, `unshift`, `valueOf`, `addListener`, `alignOrg`, `offscreenMaterialIdx`, `materialIndex`, `flags`, `fadeTime`, `fadeStartTime`, `aligny`, `horzalign`, `vertalign`, `hidewhendead`, `hidewheninmenu`, `archived`, `bigfixed`, `smallfixed`, `fromAlignScreen`, `alignScreen`, `fontScale`, `PS_STATS`
* `jikkyonextwii` (Jikkyo Powerful Pro Yakyu NEXT (Wii)): `concat`, `sortOn`, `unshift`, `NUMERIC`
* `jikkyopprowii` (Jikkyo Powerful Pro Yakyu Wii Kettei ban (Wii)): `get_id`, `user_id`, `del_num`
* `jikkyoprowii` (Jikkyo Powerful Pro Yakyu Wii (Wii)): `get_id`, `user_id`, `del_num`
* `Jyotrainwii` (Minna de Jyoshiki Training Wii (Wii)): `Jyotrainwii`, `JyoshikiData`, `bRtr3p`, `HMAC`
* `kateifestds` (Katei Kyoshi Hitman Reborn DS Vongole Festival Online (DS)): `ch_a`, `ch_b`, `lines`
* `Kssounds` (Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl)): `foreachi`, `getn`, `maxn`, `setn`, `boolean`, `userdata`, `useSkyBox`, `useTrackingCamera`, `accumulateMotion`, `stickVariables`, `gamePadToAddRemoveCharacterMap`, `VARIABLE_TYPE_INVALID`, `VARIABLE_TYPE_BOOL`, `VARIABLE_TYPE_REAL`, `testCloning`, `useSplineCompression`, `animatedSkeleton`, `MODE_ALA`, `MODE_DEPECHE`, `MODE_FURIOUS`, `FLAG_UNO`, `FLAG_ZWEI`, `TREAT_CONVEX_LIST_AS_LIST`, `TREAT_CONVEX_LIST_AS_CONVEX`, `ConvexListCollisionType`, `hkpConvexListFilter`, `hkpRayCollidableFilter`, `hkpShapeCollectionFilter`, `TtRayCstCchSim`, `hkpSimpleWorldRayCaster`, `hkpBroadPhaseCastCollector`, `hkpWorldLinearCaster`, `TtRayCstCached`, `dhkpWorldRayCaster`, `LhkpFlagCdBodyPairCollector`, `m_output`, `hkpKdTreeCollidableRaycaster`, `hkKdTreeCastCollector`, `concat`, `sortOn`, `unshift`, `valueOf`, `tpInputSystem`, `statusUser`, `pFormat`, `args`, `pPreface`, `Limportance`, `apFormat`, `filterssz`, `filterCount`, `FnumFilters`, `Ydone`, `lnumBytes`, `rows`, `cols`, `filters`, `tconcat`, `sort_comp`, `auxsort`, `tinsert`, `tremove`
* `leaderboards` (Rock Band 2 (USA)): `outfits`, `groups`, `allow_none`, `has_unlocks`, `heads`, `shop_category`, `facehair`, `ui_name`, `has_outfits`, `is_closet_category`, `OutfitProvider`, `ListProvider`, `allow_shortcut`, `sort_difficulty_part`, `show_new_release`, `allow_sort_toggle`, `store_coming_soon`, `is_active`, `set_depth`, `FilterProvider`, `DataArrayPtr`, `types`, `objects`, `num_data`, `set_offer`, `set_back_offer`, `offers`, `shake_maxangle`, `zoom_fov`, `keyframes`, `loop_keyframe`, `clamp_height`, `fade_time`, `near_plane`, `far_plane`, `use_depth_of_field`, `has_substr`, `strlen`, `str_elem`, `search_replace`, `substr`, `push_back`, `pack_color`, `unpack_color`, `set_this`, `macro_elem`, `merge_dirs`
* `locIds` (Just Dance 2014 (Europe) (En,Fr,De,Es,It,Nl)): `jdtvmychannels`, `jdtvfriends`, `jdtvhighlights`, `onlineupsell`, `onlineupsellconnect`, `jdtv_prelobby`, `progressing`, `jdtvhome`, `socialfeeds`, `ActiveMainLoop`, `filterpage`, `JDTVMain`, `jdtv_main`, `Init`, `noise_normalize`, `cRflags`, `ceacc`, `dLunitnorm`, `d_ix`, `ds_vp_couple_quantize_normalize`
* `lovegolfwii` (Wii Love Golf (Wii)): `Matched`, `movieFO`
* `luxor` (Luxor): `Matched`, `movieFO`
* `madeinoreds` (Made in Ore (DS)): `N8CMpSRMgr14CSysRecvHandleE`, `N8CMpSRMgr14CSysSendHandleE`, `UORP`, `madeinoreds`, `pGmnKXsLcjqtv6WZ`, `AlreadyRated`, `NintendoDS`, `m_no`, `w_end`, `m_type`, `m_index`, `m_enable`, `m_header`, `box_us_eu`, `m_file_id`, `contest_eu`, `T7RB`
* `mariokartwii` (Mario Kart Wii (Wii)): `inv_reply`, `info`, `GhostData`, `FriendInfo`, `StoredGhostData`, `SakeFileServer`, `SakeFileServerDev`, `regionDataArray`, `RegionData`, `regionid`, `regionname`, `contestmessage`, `courseid`, `rawdata`, `dataArray`, `numrecords`, `RankingData`, `userdata`, `profileid`, `gameData`, `scoremode`, `ScoreDatas`, `ScoreData`
* `marveltcardds` (Marvel Trading Card Game (DS)): `maxn`, `setn`, `getn`, `concat`, `foreach`, `foreachi`
* `mdungeonds` (Mysterious Dungeon: Shiren the Wanderer DS (DS)): `rescueNo`
* `micchannelwii` (Mic Chat Channel (Wii)): `kira`, `erase_all`, `filter_a`, `filter_b`, `filter_c`, `filter_d`, `telop_out`, `G_out`, `userinfo`, `friendkey`, `userdata`, `wiiid`, `GP_BM`
* `mmvdkds` (Mini Mario vs Donkey Kong (DS)): `mapid`, `sp_stats`, `map_name`, `tblMapInfo`, `player_name`, `allowed_pids`, `nintendo_name`, `tblPlayerInfo`, `tblNintendoMap`, `nintendowifi_dot_com_love`, `mmvdkds`, `NWCUSBAP`, `QhKU`, `QqKy`
* `mplayer` (MPlayer): `jdtvmychannels`, `jdtvfriends`, `jdtvhighlights`, `onlineupsell`, `onlineupsellconnect`, `jdtv_prelobby`, `progressing`, `jdtvhome`, `socialfeeds`, `ActiveMainLoop`, `filterpage`, `JDTVMain`, `jdtv_main`, `Init`, `noise_normalize`, `cRflags`, `ceacc`, `dLunitnorm`, `d_ix`, `ds_vp_couple_quantize_normalize`
* `ms2012wii` (Mario & Sonic at the London 2012 Olympic Games (Wii)): `wind_fly`, `discus_001_swish`, `swim_advance`, `menu_cursor_1p`, `obj_win`, `btn_minus`, `btn_plus`, `btn_tab_lt`, `btn_tab_rt`, `lay_btn_tab_lt`, `lay_btn_tab_rt`, `wor_sysf`, `rpl_movie`, `setsumei`
* `mua2wii` (Marvel Ultimate Alliance 2: Fusion (Wii)): `loopwait`, `tween_target`, `tween_speed`, `loopmenutime`, `scene_anim`, `wii_loadhack`, `cw_extraction`, `neverfocus`, `enabled`, `debug`, `buildhide`, `onfocus`, `startactive`, `animtext_scene`, `dialogs`, `dialog_def`, `dialog`, `hud_big`, `hud_subtitle`, `cancancel`, `autohide`, `hidehud`, `debounce`, `filename`
* `mvsdk25ds` (Mario vs Donkey Kong 2.5 (DS)): `map_name`, `tblMapInfo`, `high_score`, `tblApproval`, `offensiveid`, `player_name`, `stat_fileid`, `author_name`, `min_ratings`, `map_recordid`, `tblPlayerInfo`, `tblRegionInfo`, `approval_flag`, `nintendo_name`, `tblNintendoMap`, `tblOffensiveMap`, `allowed_regions`, `approval_recordid`, `mvsdk25ds`, `NWCUSBAP`, `AlreadyRated`, `NintendoDS`
* `Netherlands` (TouchMaster (Europe) (En,Fr,De,Es,It)): `sortOn`, `unshift`, `concat`, `FIXEDIMAGE`, `PROMO`, `DESC`, `SYMS`, `CHAN`, `SEQN`
* `nfsmwucoverds` (Need for Speed Most Wanted: Undercover (DS)): `concat`, `foreach`, `foreachi`, `getn`, `setn`, `boolean`
* `nights2wii` (NiGHTS: Journey of Dreams (Wii)): `clearFast`, `purgeEndPointsAndPairs`, `insertEndPointsAndPairs`
* `noeuds` (Ultimate Band (Europe) (En,Fr,De,Es,It,Nl)): `concat`, `sortOn`, `unshift`, `valueOf`
* `npids` (Just Dance Kids 2014 (Europe, Australia) (En,Fr,Es)): `forEach`, `unshift`, `concat`, `indexOf`, `thunk`, `sortOn`, `NUMERIC`, `valueOf`, `Boolean`
* `opfor` (Opposing Force): `aligny`, `horzalign`, `vertalign`, `hidewhendead`, `hidewheninkillcam`, `hidewhenindemo`, `overrridewhenindemo`, `hidewheninmenu`, `materialIndex`, `scaleStartTime`, `scaleTime`, `fromWidth`, `fromHeight`, `offscreenMaterialIdx`, `fxDecayStartTime`, `fxLetterTime`, `fxDecayDuration`, `fxRedactDecayStartTime`, `fxRedactDecayDuration`, `playlistCoop`, `lockdescription`, `teambased`, `setdvar`, `visible_dvar`
* `othellowii` (Othello (WiiWare)): `tofloat`, `tolower`
* `petz09ds` (Petz Catz/Dogz/Hamsterz/Babiez 2009 (DS)): `title_id`, `pet_status`, `ds_hash_key`, `ball_pets_max`, `ball_pets_min`, `ball_petf_min`, `ball_petf_max`, `pictures`, `unlocks_bitmask`, `AlreadyRated`
* `PGbounds` (UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es)): `concat`, `sortOn`, `unshift`, `valueOf`, `blurX`, `toplist`, `friends`, `DWCRnkGetParam_order`, `DWCRnkGetParam_toplist`, `DWCRnkGetParam_nearby`, `DWCRnkGetParam_friends`, `DWCstAccFriendData`, `fflags`, `utzmax`, `collFilterLayer`, `Jfrom`, `pcollector`, `hkCastPos`, `Finput`, `filters`, `xthis`, `pmovieDef`, `pdefImpl`, `rfilter`, `cols`, `FontSizeRamp`, `a_descaled`, `modelProto`, `packedFilterLayer`, `endpoint`, `hitIt`, `nearDist`, `farDist`, `minDistance`, `allHits`, `hkMonitorStream`, `aplyrpos`, `upasset`, `jthis`, `motionType`, `angularVelocity`, `linearVelocity`, `oldCenterOfMass`, `ethis`, `xphysicsBody`, `centerOfMassBeforeSwap`, `JentCount`
* `playgroundds` (Playground (DS)): `expired`, `enabled`, `map_data`, `winnerid`, `map_name`, `num_fans`, `rules_data`, `tblMapInfo`, `high_score`, `favoriteid`, `news_title`, `stat_fileid`, `WifiDWCInit`, `offensiveid`, `author_name`, `tblApproval`, `tblNewsfeed`, `min_ratings`, `WifiProcess`, `player_name`, `MAX_REQUESTS`, `WifiShutdown`, `submissionid`, `news_content`, `SYNCHRO_IDLE`, `tblFavorites`, `map_recordid`, `uploadMapFile`, `cum_downloads`, `SYNCHRO_ERROR`, `tblPlayerInfo`, `tblRegionInfo`, `approval_flag`, `finishShutdown`, `tblContestInfo`, `allowed_regions`, `name_searchable`, `cum_num_ratings`, `tblOffensiveMap`, `num_contestwins`, `REQUEST_NEWSFEED`, `tblContestNotify`, `approval_recordid`, `submit_expiration`, `tblContestHistory`, `tblContestWinners`, `tblNintendoMapInfo`, `contest_expiration`, `REQUEST_PLAYERMAPS`, `DWC_GDB_ERROR_NONE`, `lifetime_downloads`, `cum_average_rating`, `DWC_GDB_ERROR_GHTTP`, `syncAllFriendStatsEx`, `REQUEST_SEARCHRANDOM`, `REQUEST_REGIONACCESS`, `tblJoinMapPlayerInfo`, `lifetime_num_ratings`, `DWC_GDB_ERROR_BAD_MAX`, `DWC_GDB_ERROR_UNKNOWN`, `getCreatorsAvgRatings`, `SYNCHRO_FILESCOMPLETE`, `tblContestSubmissions`, `tblJoinPlayerAllStats`, `REQUEST_CONTESTWINNERS`, `WifiGdbRequestCallback`, `contest_average_rating`, `downloadPublicMapStats`, `REQUEST_SEARCHAPPROVED`, `REQUEST_SEARCHCREATORS`, `REQUEST_CONTESTHISTORY`, `SYNCHRO_UPDATEFAVORITE`, `SYNCHRO_DELETEFAVORITE`, `tblJoinPlayerFavorites`, `REQUEST_CHECKMAPRECORDS`, `DownloadUpdatedMapStats`, `SYNCHRO_DELETEMAPRECORD`, `DWC_GDB_ERROR_NOT_LOGIN`, `AlreadyRated`
* `pokemondpds` (Pokemon Diamond-Pearl (DS)): `matches`
* `pokemonplatds` (Pokemon Platinum (DS)): `matches`
* `PSounds` (UFC Personal Trainer - The Ultimate Fitness System (Europe) (En,Fr,De,Es,Nl)): `concat`, `sortOn`, `unshift`, `valueOf`, `blurX`, `ttoplist`, `friends`, `DWCRnkGetParam_order`, `DWCRnkGetParam_toplist`, `DWCRnkGetParam_nearby`, `DWCRnkGetParam_friends`, `lfriends`, `DWCstAccFriendData`, `flags`, `login_id`, `utzmax`, `collFilterLayer`, `Jfrom`, `pcollector`, `hkCastPos`, `Finput`, `filters`, `xthis`, `pmovieDef`, `pdefImpl`, `rfilter`, `cols`, `FontSizeRamp`, `a_descaled`, `modelProto`, `packedFilterLayer`, `Vkendpoint`, `hitIt`, `nearDist`, `farDist`, `minDistance`, `allHits`, `hkMonitorStream`, `m_start`, `m_end`, `m_capacity`, `Jplyrpos`, `Sthis`, `yparam`, `motionType`, `angularVelocity`, `linearVelocity`, `oldCenterOfMass`, `physicsBody`, `Nthis`, `aphysicsBody`, `tcenterOfMassBeforeSwap`, `Finit`
* `puyo2wii` (Puyo Puyo Tsu (Wii)): `tofloat`, `tolower`, `toupper`, `substr`
* `puyowii` (Puyo Puyo (Wii)): `tofloat`, `tolower`, `toupper`, `substr`
* `PVBounds` (UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es)): `concat`, `sortOn`, `unshift`, `valueOf`, `blurX`, `toplist`, `friends`, `DWCRnkGetParam_order`, `DWCRnkGetParam_toplist`, `DWCRnkGetParam_nearby`, `DWCRnkGetParam_friends`, `DWCstAccFriendData`, `fflags`, `utzmax`, `collFilterLayer`, `Jfrom`, `pcollector`, `hkCastPos`, `Finput`, `filters`, `xthis`, `pmovieDef`, `pdefImpl`, `rfilter`, `cols`, `FontSizeRamp`, `a_descaled`, `modelProto`, `packedFilterLayer`, `endpoint`, `hitIt`, `nearDist`, `farDist`, `minDistance`, `allHits`, `hkMonitorStream`, `aplyrpos`, `upasset`, `jthis`, `motionType`, `angularVelocity`, `linearVelocity`, `oldCenterOfMass`, `ethis`, `xphysicsBody`, `centerOfMassBeforeSwap`, `JentCount`
* `QAbounds` (UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es)): `concat`, `sortOn`, `unshift`, `valueOf`, `blurX`, `toplist`, `friends`, `DWCRnkGetParam_order`, `DWCRnkGetParam_toplist`, `DWCRnkGetParam_nearby`, `DWCRnkGetParam_friends`, `DWCstAccFriendData`, `fflags`, `utzmax`, `collFilterLayer`, `Jfrom`, `pcollector`, `hkCastPos`, `Finput`, `filters`, `xthis`, `pmovieDef`, `pdefImpl`, `rfilter`, `cols`, `FontSizeRamp`, `a_descaled`, `modelProto`, `packedFilterLayer`, `endpoint`, `hitIt`, `nearDist`, `farDist`, `minDistance`, `allHits`, `hkMonitorStream`, `aplyrpos`, `upasset`, `jthis`, `motionType`, `angularVelocity`, `linearVelocity`, `oldCenterOfMass`, `ethis`, `xphysicsBody`, `centerOfMassBeforeSwap`, `JentCount`
* `quizmagicds` (Quiz Magic Academy DS (DS)): `matches`
* `r0Records` (UFC Personal Trainer - The Ultimate Fitness System (Europe) (En,Fr,De,Es,Nl)): `concat`, `sortOn`, `unshift`, `valueOf`, `blurX`, `ttoplist`, `friends`, `DWCRnkGetParam_order`, `DWCRnkGetParam_toplist`, `DWCRnkGetParam_nearby`, `DWCRnkGetParam_friends`, `lfriends`, `DWCstAccFriendData`, `flags`, `login_id`, `utzmax`, `collFilterLayer`, `Jfrom`, `pcollector`, `hkCastPos`, `Finput`, `filters`, `xthis`, `pmovieDef`, `pdefImpl`, `rfilter`, `cols`, `FontSizeRamp`, `a_descaled`, `modelProto`, `packedFilterLayer`, `Vkendpoint`, `hitIt`, `nearDist`, `farDist`, `minDistance`, `allHits`, `hkMonitorStream`, `m_start`, `m_end`, `m_capacity`, `Jplyrpos`, `Sthis`, `yparam`, `motionType`, `angularVelocity`, `linearVelocity`, `oldCenterOfMass`, `physicsBody`, `Nthis`, `aphysicsBody`, `tcenterOfMassBeforeSwap`, `Finit`
* `Rabgohomewii` (Rabbids Go Home (Wii)): `PlayMap`, `MouseUp`
* `racedriverds` (Race Driver (DS)): `concat`, `foreach`, `foreachi`, `getn`, `setn`, `boolean`
* `raw2009wii` (WWE Smackdown! vs RAW 2009 (Wii)): `foreachi`, `getn`, `maxn`, `setn`, `boolean`, `userdata`
* `raymanrr2wii` (Rayman Raving Rabbids 2 (Wii)): `concat`, `sortOn`, `toString`, `unshift`, `valueOf`, `addListener`
* `raymanRR3wii` (Rayman Raving Rabbids 3 (Wii)): `concat`, `sortOn`, `toString`, `unshift`, `valueOf`, `addListener`
* `rdgridds` (Race Driver: Grid (DS)): `concat`, `foreach`, `foreachi`, `getn`, `setn`, `boolean`
* `redcards` (FIFA Soccer 11 (USA) (En,Fr,Es)): `FIXEDIMAGE`, `PROMO`, `DESC`, `NUMROW`, `SYMS`, `CHAN`, `SEQN`, `nodeName`, `parentNode`, `previousSibling`, `NodeName`, `sortOn`, `unshift`, `toString`, `concat`
* `reloadeuwii` (Reload (Wii)): `text_id`, `foreachi`, `getn`, `maxn`, `setn`, `boolean`
* `reloadtdwii` (Reload: Target Down (Wii)): `text_id`, `foreachi`, `getn`, `maxn`, `setn`, `boolean`
* `ruids` (UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es)): `concat`, `sortOn`, `unshift`, `valueOf`, `blurX`, `toplist`, `friends`, `DWCRnkGetParam_order`, `DWCRnkGetParam_toplist`, `DWCRnkGetParam_nearby`, `DWCRnkGetParam_friends`, `DWCstAccFriendData`, `fflags`, `utzmax`, `collFilterLayer`, `Jfrom`, `pcollector`, `hkCastPos`, `Finput`, `filters`, `xthis`, `pmovieDef`, `pdefImpl`, `rfilter`, `cols`, `FontSizeRamp`, `a_descaled`, `modelProto`, `packedFilterLayer`, `endpoint`, `hitIt`, `nearDist`, `farDist`, `minDistance`, `allHits`, `hkMonitorStream`, `aplyrpos`, `upasset`, `jthis`, `motionType`, `angularVelocity`, `linearVelocity`, `oldCenterOfMass`, `ethis`, `xphysicsBody`, `centerOfMassBeforeSwap`, `JentCount`
* `sballrevwii` (Spaceball: Revolution (WiiWare)): `concat`, `sortOn`, `unshift`, `valueOf`
* `sdamigowii` (Samba de Amigo (Wii)): `nextpage`, `prevpage`, `myranks`, `topranks`, `friendranks`
* `shirends2ds` (Fushigi no Dungeon: Furai no Shiren DS2 (DS)): `rescueNo`
* `shirenUSEUds` (Mysterious Dungeon: Shiren the Wanderer DS (US-EU) (DS)): `rescueNo`, `SND_BGM_M_INTRO`
* `simsflyerswii` (MySims Flyers (Wii)): `concat`, `sortOn`, `toString`, `unshift`, `valueOf`, `foreachi`, `getn`, `maxn`, `setn`, `DynamicPoolClient`
* `slclothingds` (Style Lab: Clothing (DS)): `AlreadyRated`, `STAT`
* `smashbrosxwii` (Dairantou Smash Brothers X (Wii)): `simpleStage7Tbl`, `simpleStage8Tbl`, `simpleStage9Tbl`, `simpleStage10Tbl`, `simpleStageB2Tbl`, `simpleStage11Tbl`, `tblSizeTbl`, `sqSingleSimple`, `gfSequence`, `sqSingleAllstar`, `scMemoryChange`, `scSelctCharacter`, `scMelee`
* `sonic2010wii` (SONIC 2010 (Wii)): `Hips`, `Hand_L`, `Hand_R`
* `sonicbkwii` (Sonic and the Black Knight (Wii)): `Hbrightpass`, `Hbloom_scale`, `Hdead_line`, `Helements`, `yfog`, `glare_frame`
* `spades` (Hasbro's Spades): `setUTCMonth`, `setUTCSeconds`, `setYear`, `sqrt`, `substr`, `eventPhase`, `expandEntityReferences`, `fgColor`, `filename`, `firstChild`, `fontFamily`, `fontSize`, `fontSizeAdjust`
* `spectro2wii` (Spectrobes 2 (Wii)): `PlayInfo`, `NodeMix`, `DrawOpa`
* `spectrobes2ds` (Kaseki Choshinka Spectrobes 2 (DS)): `honors`, `imagefile`, `animIndex`, `stats`, `stat`, `dxdAvatarURL`, `assetRootURL`, `lbGetTopURL`, `lbGetUserURL`, `generalid`, `requestURL`, `submitURL`, `statsSetURL`
* `supsf2wii` (Super Street Fighter II - The New Challengers (Wii)): `tofloat`, `tolower`, `toupper`, `substr`
* `syachi2ds` (syachi 2 (DS)): `MYSTATUS`, `LAST_LOGIN_DATETIME`, `INITIAL_PROFILE_ID`, `NOW_PROFILE_ID`, `RECORD_SAVE_IDX`, `WIFICUP_POKEMON_PARTY`, `IRAJ`, `fZrUY6SVMLp4tdmB`, `REGCARD_J`, `CHEATS_COUNTER`, `DISCONNECTS_COUNTER`, `CHEATS_WIFICUP_COUNTER`, `NUM_SINGLE_WIN_COUNTER`, `AlreadyRated`
* `tarlawdartwii` (Target Toss Pro: Lawn Darts (Wii)): `foreach`, `getn`, `maxn`, `setn`, `boolean`
* `test1` (test1): `tblId`, `rateAI`, `rateHP`, `EnemyHP`, `handi`
* `texCds` (Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl)): `foreachi`, `getn`, `maxn`, `setn`, `boolean`, `userdata`, `useSkyBox`, `useTrackingCamera`, `accumulateMotion`, `stickVariables`, `gamePadToAddRemoveCharacterMap`, `VARIABLE_TYPE_INVALID`, `VARIABLE_TYPE_BOOL`, `VARIABLE_TYPE_REAL`, `testCloning`, `useSplineCompression`, `animatedSkeleton`, `MODE_ALA`, `MODE_DEPECHE`, `MODE_FURIOUS`, `FLAG_UNO`, `FLAG_ZWEI`, `TREAT_CONVEX_LIST_AS_LIST`, `TREAT_CONVEX_LIST_AS_CONVEX`, `ConvexListCollisionType`, `hkpConvexListFilter`, `hkpRayCollidableFilter`, `hkpShapeCollectionFilter`, `TtRayCstCchSim`, `hkpSimpleWorldRayCaster`, `hkpBroadPhaseCastCollector`, `hkpWorldLinearCaster`, `TtRayCstCached`, `dhkpWorldRayCaster`, `LhkpFlagCdBodyPairCollector`, `m_output`, `hkpKdTreeCollidableRaycaster`, `hkKdTreeCastCollector`, `concat`, `sortOn`, `unshift`, `valueOf`, `tpInputSystem`, `statusUser`, `pFormat`, `args`, `pPreface`, `Limportance`, `apFormat`, `filterssz`, `filterCount`, `FnumFilters`, `Ydone`, `lnumBytes`, `rows`, `cols`, `filters`, `tconcat`, `sort_comp`, `auxsort`, `tinsert`, `tremove`
* `tmntsmashwii` (TMNT Smash Up (Wii)): `tblId`, `rateAI`, `rateHP`, `EnemyHP`, `handi`
* `trackmania2ds` (Trackmania DS 2 (DS)): `concat`, `foreach`, `foreachi`, `getn`, `setn`, `boolean`
* `trkmaniawii` (Trackmania (Wii)): `goldSize`, `silverFile`, `silverSize`, `bronzeFile`, `bronzeSize`, `isValidated`, `customDLC`, `TrackDownloadFailedMessage`, `WWWWWWWWWW`, `WifiShareWait`, `avatar`, `wins`, `loses`, `WifiNumFriends`, `WifiNumRivals`, `DataShareInsufficentSpaceTitle`, `DataShareInsufficentSpace`, `trackID`, `ghostID`, `ghostSize`, `ghostTime`, `TrackLoadFailedTitle`, `GhostDownloadFailedMessage`, `CustomDataSaveGhostTitle`, `CustomDataOverwriteGhostMsg`, `WifiTrackRecordDLoadTitle`, `WifiTrackRecordDLoadMsg`, `WifiFindFriendsRivals`, `WifiRankFriendsRivals`, `WifiNumFriendsRivals`, `WifiRankName`, `WifiWin`, `WifiRankingWait`, `NetWait`, `ETHelpButton`, `foreach`, `getn`, `maxn`, `setn`, `boolean`
* `Ubounds` (Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl)): `foreachi`, `getn`, `maxn`, `setn`, `boolean`, `userdata`, `useSkyBox`, `useTrackingCamera`, `accumulateMotion`, `stickVariables`, `gamePadToAddRemoveCharacterMap`, `VARIABLE_TYPE_INVALID`, `VARIABLE_TYPE_BOOL`, `VARIABLE_TYPE_REAL`, `testCloning`, `useSplineCompression`, `animatedSkeleton`, `MODE_ALA`, `MODE_DEPECHE`, `MODE_FURIOUS`, `FLAG_UNO`, `FLAG_ZWEI`, `TREAT_CONVEX_LIST_AS_LIST`, `TREAT_CONVEX_LIST_AS_CONVEX`, `ConvexListCollisionType`, `hkpConvexListFilter`, `hkpRayCollidableFilter`, `hkpShapeCollectionFilter`, `TtRayCstCchSim`, `hkpSimpleWorldRayCaster`, `hkpBroadPhaseCastCollector`, `hkpWorldLinearCaster`, `TtRayCstCached`, `dhkpWorldRayCaster`, `LhkpFlagCdBodyPairCollector`, `m_output`, `hkpKdTreeCollidableRaycaster`, `hkKdTreeCastCollector`, `concat`, `sortOn`, `unshift`, `valueOf`, `tpInputSystem`, `statusUser`, `pFormat`, `args`, `pPreface`, `Limportance`, `apFormat`, `filterssz`, `filterCount`, `FnumFilters`, `Ydone`, `lnumBytes`, `rows`, `cols`, `filters`, `tconcat`, `sort_comp`, `auxsort`, `tinsert`, `tremove`
* `ufcfitwii` (UFC Fitness Trainer (Wii)): `concat`, `sortOn`, `unshift`, `valueOf`, `blurX`, `toplist`, `friends`, `DWCRnkGetParam_order`, `DWCRnkGetParam_toplist`, `DWCRnkGetParam_nearby`, `DWCRnkGetParam_friends`, `DWCstAccFriendData`, `fflags`, `utzmax`, `collFilterLayer`, `Jfrom`, `pcollector`, `hkCastPos`, `Finput`, `filters`, `xthis`, `pmovieDef`, `pdefImpl`, `rfilter`, `cols`, `FontSizeRamp`, `a_descaled`, `modelProto`, `packedFilterLayer`, `endpoint`, `hitIt`, `nearDist`, `farDist`, `minDistance`, `allHits`, `hkMonitorStream`, `aplyrpos`, `upasset`, `jthis`, `motionType`, `angularVelocity`, `linearVelocity`, `oldCenterOfMass`, `ethis`, `xphysicsBody`, `centerOfMassBeforeSwap`, `JentCount`
* `ultibandwii` (Ultimate Band (Wii)): `concat`, `sortOn`, `unshift`, `valueOf`
* `Vtmethods` (Dood's Big Adventure (Europe, Australia) (En,Fr,De,Es,It,Nl)): `foreachi`, `getn`, `maxn`, `setn`, `boolean`, `userdata`, `useSkyBox`, `useTrackingCamera`, `accumulateMotion`, `stickVariables`, `gamePadToAddRemoveCharacterMap`, `VARIABLE_TYPE_INVALID`, `VARIABLE_TYPE_BOOL`, `VARIABLE_TYPE_REAL`, `testCloning`, `useSplineCompression`, `animatedSkeleton`, `MODE_ALA`, `MODE_DEPECHE`, `MODE_FURIOUS`, `FLAG_UNO`, `FLAG_ZWEI`, `TREAT_CONVEX_LIST_AS_LIST`, `TREAT_CONVEX_LIST_AS_CONVEX`, `ConvexListCollisionType`, `hkpConvexListFilter`, `hkpRayCollidableFilter`, `hkpShapeCollectionFilter`, `TtRayCstCchSim`, `hkpSimpleWorldRayCaster`, `hkpBroadPhaseCastCollector`, `hkpWorldLinearCaster`, `TtRayCstCached`, `dhkpWorldRayCaster`, `LhkpFlagCdBodyPairCollector`, `m_output`, `hkpKdTreeCollidableRaycaster`, `hkKdTreeCastCollector`, `concat`, `sortOn`, `unshift`, `valueOf`, `tpInputSystem`, `statusUser`, `pFormat`, `args`, `pPreface`, `Limportance`, `apFormat`, `filterssz`, `filterCount`, `FnumFilters`, `Ydone`, `lnumBytes`, `rows`, `cols`, `filters`, `tconcat`, `sort_comp`, `auxsort`, `tinsert`, `tremove`
* `wormsow2ds` (Worms Open Warfare 2 (DS)): `has_empty`, `name_variable`, `type_variable`, `confirm_dialog`, `confirm_variable`, `pressed_image`, `selected_image`, `disabled_image`, `selected_value`, `filename`
* `wrldgoowii` (World of Goo (WiiWare)): `cotm`, `wogc`
* `xiicoords` (UFC Personal Trainer - The Ultimate Fitness System (USA) (En,Fr,Es)): `concat`, `sortOn`, `unshift`, `valueOf`, `blurX`, `toplist`, `friends`, `DWCRnkGetParam_order`, `DWCRnkGetParam_toplist`, `DWCRnkGetParam_nearby`, `DWCRnkGetParam_friends`, `DWCstAccFriendData`, `fflags`, `utzmax`, `collFilterLayer`, `Jfrom`, `pcollector`, `hkCastPos`, `Finput`, `filters`, `xthis`, `pmovieDef`, `pdefImpl`, `rfilter`, `cols`, `FontSizeRamp`, `a_descaled`, `modelProto`, `packedFilterLayer`, `endpoint`, `hitIt`, `nearDist`, `farDist`, `minDistance`, `allHits`, `hkMonitorStream`, `aplyrpos`, `upasset`, `jthis`, `motionType`, `angularVelocity`, `linearVelocity`, `oldCenterOfMass`, `ethis`, `xphysicsBody`, `centerOfMassBeforeSwap`, `JentCount`
* `yakumanwii` (Yakuman Wii (WiiWare)): `MiiNull`, `Arrow_L`, `Arrow_R`, `Tenpai`, `Noten`, `NewIcon`

