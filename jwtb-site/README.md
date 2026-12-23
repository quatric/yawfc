# jwtb-site

The page templates of the Jam with the Band song site (jwtb.yawfc.com), written in Astro. They build into `../jwtb/web`,
which the Go package `jwtb` embeds: the Astro pages are Go `html/template` files (the `{{…}}` actions come from the
`Go` component), and wwfc fills in the songs per request. The built files are committed, so the Go build needs no Node.

    npm install && npm run build    # after changing anything here; commit jwtb/web too

Pages are in `src/pages/t`, the shared document in `src/layouts/Base.astro`, and `public/` holds the CSS, JS and images.

## The player

Song pages play the song in the browser: `jwtb/score.go` turns the game's song file into notes (`/songs/<id>/score.json`)
and `public/assets/player.js` plays them with FluidR3 General MIDI recordings from
[midi-js-soundfonts](https://github.com/gleitz/midi-js-soundfonts). The format and chord tables follow
[Degausser](https://github.com/AdibSurani/Degausser) (MIT).

## Sounds

Copy `Snd/sound_data.sdat` from your own Jam with the Band cartridge dump (`ndstool -x game.nds -d files`) to
`jwtb-sounds/` beside wwfc, then restart it. The player then uses the game's samples and envelopes. The archive is
Nintendo's and is not committed; without it the player uses General MIDI.

## Fonts

FOT-Rodin NTLG Pro is licensed and not committed. Put `rodin-ntlg-M.woff2`, `-B` and `-UB` in `jwtb-fonts/` beside wwfc.
