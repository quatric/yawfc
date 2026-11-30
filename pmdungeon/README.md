# Pelipper Test

Python WFC re-implementation for PMD:Explorers.
And now PMD:WiiWare.

> Vendored into YAWFC from [irdkwia/pelipper-test](https://github.com/irdkwia/pelipper-test) (GPL-3.0, see `LICENSE` in this folder),
> with YAWFC's local changes. In YAWFC, player logins (GPCM/QR2) go through the Go `wwfc` server instead of `tcpserver.py`/`udpserver.py`,
> and HTTP NAS traffic for the game's domain is routed here by `tools/l4front`.
>
> Private keys are not included. Before running the HTTPS servers, provide your own `cert/server.key` and `cert/other/key.pem`
> matching the certificates in `cert/`. Discord and email notifications are off until you set `DISCORD_TOKEN` and `EMAIL_ACCOUNT`
> in `structure/constants.py`.

## How to use

### Pre-config

Clone this repository.
You need python3 installed.
Once installed, run `pip install -r requirements.txt`.

In `structure/constants.py`, change `SERVER_ADDR` to your server's public ip
(or local ip if you want to test it locally **Note: Never set it as 127.0.0.1 or localhost, use one of your network interface ip instead**)

**NEW:** In `structure/constants.py`, you can also select `SERVER_MODE` between `MODE_DS` and `MODE_WII` for which game you want to support. **IMPORTANT** This decision must be made at setup time, you cannot support both games with the same setup.

Run `python query/createdb.py` to create a new empty database. You can also run `python query/populatedb.py` to populate your database with some minimal data for Wonder Mail S support.

Then run `runservers.sh` or `runservers.bat` according to your operating system.

**If you can't run these scripts**
Then run each of these scripts: 
- `python dnsserver.py` - Minimal DNS Server
- `python httpserver.py` - Main HTTP Server
- `python shttpserver.py` - Main HTTPS Server (forwards to HTTP for DS requests, Second HTTPS for others)
- `python shttpserver2.py` - Second HTTPS Server
- `python tcpserver.py` - TCP Server
- `python tcpserver2.py` - Second TCP Server
- `python udpserver.py` - UDP Server

Your Nintendo DS system must be connected to your server setting the
DNS as the ip you set for SERVER_ADDR (which, since the NDS doesn't let
you configure it as 127.0.0.1, needs to be one of your network interface)