# YAWFC — Yet Another Wi-Fi Connection Revival
YAWFC is a server replacement for the late Nintendo Wi-Fi Connection, forked from [WiiLink WFC](https://github.com/WiiLink24/wfc-server).

> [!IMPORTANT]
> This project is **only** for games and features that are **not** supported by any other revival (Wiimmfi, WiiLink WFC, etc.).
> If your game already works on an existing revival, use that revival instead. Please don't report issues here for games other revivals already support.

Currently this covers the online modes of:
- Mario vs. Donkey Kong: March of the Minis (DS)
- Mario vs. Donkey Kong: Mini-Land Mayhem! (DS)
- Pokémon Mystery Dungeon: Explorers of Time/Darkness/Sky (DS) and Adventure Squad (WiiWare), using the
  [Pelipper Test](https://github.com/irdkwia/pelipper-test) server in [`pmdungeon/`](pmdungeon/) (GPL-3.0) for its game services

## Setup
You will need:
- PostgreSQL

1. Create a PostgreSQL database. Note the database name, username, and password.
2. Use the `schema.sql` found in the root of this repo and import it into your PostgreSQL database.
3. Copy `config_example.xml` to `config.xml` and insert all the correct data. Set `apiSecret` to a real value, or the API endpoints will refuse all requests.
4. Run `go build`. The resulting executable `wwfc` is the executable of the server.
5. For Mini-Land Mayhem, apply `seed_mlm.sql` to the database after the schema.

## License
AGPL-3.0, the same as the upstream WiiLink WFC server. See `LICENSE`.
`pmdungeon/` is GPL-3.0 (by irdkwia); see `pmdungeon/LICENSE`.
