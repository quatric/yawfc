# Launch countdown and backlinks

## Launch time

yawfc.com, mvdk.yawfc.com and jwtb.yawfc.com open together at **11:00 AM on Saturday 19 December 2026, US Central time (CST, UTC-6)**,
which is `2026-12-19T17:00:00Z`. Until then visitors see a countdown.

The instant is written in two places; change both:

- `site/src/data/launch.js` (`launchAt`, `launchLabel`): yawfc.com. `site/public/launch.js` reads it from the `data-launch-at`
  attribute of `<html>`, shows the countdown instead of the page (and sends `/error/` back to `/`), and opens the site by itself at
  zero. This is client-side, so it is a launch moment, not access control: the page's HTML is public. Rebuild with `npm run build`.
- `jwtb/jwtb.go` (`LaunchAt`): jwtb.yawfc.com. Here the server decides: before `LaunchAt` every page answers `503` with the countdown
  (`Retry-After`, `noindex`); `/assets/`, `/api/`, `/robots.txt` and the moderator page `/admin/` stay up. Needs a new `wwfc` binary.

mvdk.yawfc.com is not served by this repository (only its URL is, in `sake/mvdk_events.go`), so it cannot have a countdown of its own
here. On the live server all three hosts are gated in Caddy instead (`deploy/launch/`): until `1797699600` (`2026-12-19T17:00:00Z`) every
path of yawfc.com, mvdk.yawfc.com and jwtb.yawfc.com answers with the countdown page, and Caddy opens them by itself at that second.
That is the gate that matters in production; the two in-site countdowns above are the fallback where Caddy's is not in front.

## Backlinks for the games YAWFC hosts

Games YAWFC runs itself (`server: 'yawfc'` in `site/src/data/games.js`), as opposed to games it routes to another revival, link
back to the instructions for connecting to YAWFC's DNS:

- yawfc.com: the "How do I connect?" section has the steps and lists every hosted game (Mario vs. Donkey Kong and Jam with the Band link to
  their own sites); the Service cell of each hosted game in the compatibility table links to it (`#connect`).
- jwtb.yawfc.com: a "Connect your DS to YAWFC" panel (`#connect`) with the steps and a link to https://yawfc.com/#connect.
- mvdk.yawfc.com: add the same panel. HTML to paste:

```html
<section id="connect">
  <h2>Connect your DS to YAWFC</h2>
  <p>These levels are served by <a href="https://yawfc.com/#connect" rel="noopener">YAWFC</a>. To play and share them, point your DS or DSi at YAWFC's DNS:</p>
  <ol>
    <li>Open the game's Wi-Fi settings (Nintendo Wi-Fi Connection settings), pick a connection and choose Advanced Setup.</li>
    <li>Set <strong>Auto-obtain DNS</strong> to No, then enter <code>95.217.72.119</code> as the primary DNS and <code>1.1.1.1</code> as the secondary DNS.</li>
    <li>Save, run the connection test and open the game's online level sharing.</li>
  </ol>
  <p>More games and the full guide are on <a href="https://yawfc.com/#connect" rel="noopener">yawfc.com</a>.</p>
</section>
```

Games routed to another revival (AltWFC, WiiLink WFC, Wiimmfi and the rest) are not linked this way: their own revival's site has
the instructions that apply to it.
