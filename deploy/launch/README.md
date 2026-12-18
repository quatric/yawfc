# Launch gate (Caddy)

yawfc.com, mvdk.yawfc.com and jwtb.yawfc.com open together at 11:00 AM on Saturday 19 December 2026, US Central time (CST, UTC-6):
`2026-12-19T17:00:00Z`, Unix time `1797699600`. Until then Caddy answers every request on those three hosts with `index.html` from this folder
(a countdown). At that instant Caddy stops matching and the real sites show, with no deploy and no reload: the gate is the time
comparison in the `(prelaunch)` snippet, which reads Caddy's clock for each request.

Put this folder at `/var/www/launch` on the web server (`index.html` and `launch-logo.png`), copy the FOT-Rodin subsets there as
`/var/www/launch/fonts/` (`cp -a /var/www/yawfc/fonts /var/www/launch/fonts`; they are licensed, so not in the repository) and add the snippet to the Caddyfile:

```caddyfile
(prelaunch) {
	@prelaunch expression int({time.now.unix}) < 1797699600
	handle @prelaunch {
		header Cache-Control "no-store"
		header X-Robots-Tag "noindex, nofollow"
		root * /var/www/launch
		try_files {path} /index.html
		file_server
	}
}

yawfc.com {
	import prelaunch
	encode zstd gzip
	handle {
		root * /var/www/yawfc
		try_files {path} {path}/index.html
		file_server
	}
}
```

`mvdk.yawfc.com` and `jwtb.yawfc.com` get `import prelaunch` as their first line the same way (it has to come before their other
`handle` blocks or `reverse_proxy`). The three sites had HTTP basic auth until the countdown went up; it is gone, so after the launch
time they are public. The moderator routes of the API still need the API secret (`apiSecret` in `config.xml`) and the jwtb
moderator page its own sign-in.

To move the launch, change the number in the snippet (`date -j -f '%Y-%m-%d %H:%M:%S %z' '2026-12-19 11:00:00 -0600' +%s` on macOS),
`data-launch-at` in `index.html`, and the other places in `docs/launch-and-backlinks.md`. The gate answers `200` (a file server cannot
set a status), with `noindex` and `no-store`.
