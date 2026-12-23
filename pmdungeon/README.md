# pmdungeon

The game services of Pokémon Mystery Dungeon: Adventure Squad (WiiWare) for YAWFC: team trading, rescue
(SOS / A-OK / Thank-You) mail, Wonder Mail downloads, notification sign-up, and the NAS login the game uses.

It is a Go port of irdkwia's [Pelipper Test](https://github.com/irdkwia/pelipper-test) (GPL-3.0, see `LICENSE`)
in its Wii mode, including the local changes it had in YAWFC. Player logins (GPCM/QR2) go through the main `wwfc`
server, and `tools/l4front` routes HTTP for `*.pokewii.net` here. The DS games (Explorers of Time/Darkness/Sky) are
served by SkyTemple's revival and are routed there by `wwfc`.

## Running

```
go build -o pmdungeon ./pmdungeon
./pmdungeon -http :80 -db postgres://user:pass@localhost/db
```

Flags: `-http` (comma-separated addresses), `-tls` with `-cert`/`-key` for an HTTPS listener, `-dns` with `-public`
for the small resolver for `*.pokewii.net`, `-capture` (request/response capture directory, empty disables) and
`-server-addr`. `-internal` (default `127.0.0.1:8181`) is a second listener with the login lookup `wwfc` uses (set `PMD_URL`
to it); never route the Internet to it. An empty database is created with the dungeon names on first start. `pmdungeon.service` is the
systemd unit used in production.

Optional integrations are configured through the environment:

| Variable | Use |
| --- | --- |
| `PMD_SENTRY_DSN` | Report request errors to Sentry: the error text with player details replaced, plus the method and path. The rest of the request (address, query, headers) is never sent |
| `PMD_DISCORD_TOKEN`, `PMD_DISCORD_CHANNEL_ID` | Discord DMs and the public rescue feed |
| `PMD_SMTP_SERVER` (`host:port`), `PMD_SMTP_USER`, `PMD_SMTP_PASSWORD` | E-mail notifications (STARTTLS) |

## Differential testing

`harness/` replays recorded game traffic against the original Python server and this port and requires identical
responses and identical final databases:

```
harness/run.sh <pelipper-test checkout with database/ and capture/> <pmdungeon binary> [requests]
```

Both sides run with a fixed random seed and a frozen clock (`PMD_DETERMINISTIC`), and with notifications off.
