# Backlinks for the games YAWFC hosts

Games YAWFC runs itself (`server: 'yawfc'` in `site/src/data/games.js`), as opposed to games it routes to another revival, link
back to the instructions for connecting to YAWFC's DNS:

- yawfc.com: the "How do I connect?" section has the steps and lists every hosted game (Mario vs. Donkey Kong, Jam with the Band and Wii Music link to
  their own sites); the Service cell of each hosted game in the compatibility table links to it (`#connect`).
- jwtb.yawfc.com: a "Connect your DS to YAWFC" panel (`#connect`) with the steps and a link to https://yawfc.com/#connect.
- wiimusic.quatricsoftware.com: linked from the homepage's featured games, the hosted list and /games/wii-music/; its footer links to https://yawfc.com/.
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

## Leaderboards

https://yawfc.com/leaderboards/ lists the games with scores. Each game's leaderboard page names the revival it connects to and links
back to it: YAWFC's games to their `/games/<slug>/` page and the connect steps, other revivals' games to their own leaderboard page.
The navbar and every hosted game's page link to the leaderboards.
