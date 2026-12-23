# pmdungeon

The game services of Pokémon Mystery Dungeon: Adventure Squad (WiiWare) for YAWFC: team trading, rescue
(SOS / A-OK / Thank-You) mail, Wonder Mail downloads, notification sign-up, and the NAS login the game uses.

It is a Go port of irdkwia's [Pelipper Test](https://github.com/irdkwia/pelipper-test) (GPL-3.0, see `LICENSE`)
in its Wii mode, including the local changes it had in YAWFC. It is part of the `wwfc` server: the NAS hands it every
request for a `*.pokewii.net` host (or the configured server address), on its usual port and on port 81, and GPCM checks its login tokens. The DS games
(Explorers of Time/Darkness/Sky) are served by SkyTemple's revival and are routed there by `wwfc`.

## Configuration

Tables live in the `pmdungeon` schema of the server's database and are created, with the dungeon names, on first
start. In `config.xml`, all optional:

```xml
<pmdungeon>
    <port>81</port>                              <!-- the games use it; the NAS listens here too (0 disables) -->
    <serverAddress>203.0.113.1</serverAddress>   <!-- shown on the index page; requests naming it are PMD's -->
    <captureDir>pmdungeon-capture</captureDir>   <!-- request/response captures; empty disables -->
    <dnsAddress>10.0.0.2:53</dnsAddress>         <!-- small resolver for *.pokewii.net -->
    <publicIP>203.0.113.1</publicIP>             <!-- what that resolver answers -->
</pmdungeon>
```

Optional integrations are configured through the environment:

| Variable | Use |
| --- | --- |
| `PMD_SENTRY_DSN` | Report request errors to Sentry: the error text with player details replaced, plus the method and path. The rest of the request (address, query, headers) is never sent |
| `PMD_DISCORD_TOKEN`, `PMD_DISCORD_CHANNEL_ID` | Discord DMs and the public rescue feed |
| `PMD_SMTP_SERVER` (`host:port`), `PMD_SMTP_USER`, `PMD_SMTP_PASSWORD` | E-mail notifications (STARTTLS) |

## Differential testing

`harness/` replays recorded game traffic against the original Python server and a running `wwfc` and requires identical
responses and identical final databases. It needs `python3`, a local PostgreSQL (`psql`, `createdb`) and `go`:

```
harness/run.sh <pelipper-test checkout with database/ and capture/> [requests]
```

Both sides run with a fixed random seed and a frozen clock (`PMD_DETERMINISTIC`), and with notifications off.
