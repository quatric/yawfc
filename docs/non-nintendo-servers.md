# Games with servers not run by Nintendo

Found by static analysis of the Wii, WiiWare, DS, DSiWare and Channel dumps (December 2026): every title whose main executable
contains a hostname that is not a Nintendo one. 155 titles. This is a lead list, not a verdict: a hostname can be dead code, and
nothing here was probed for whether the server is still alive or already revived.

* **WFC** = the game also uses Nintendo Wi-Fi Connection (GameSpy name found). **DLS1** = it also contains the DLS1 client.
* **Regions** = number of dumped regional builds sharing that entry.
* Hosts ending `.online` / `.live` look like a revival domain patched into the game, i.e. someone already replaced that server.

## By server

| Server domain | Titles |
|---|---|
| `demonware.net` | 24 |
| `pokemon-gl.com` | 24 |
| `ubisoft.com` | 14 |
| `square-enix.com` | 12 |
| `ubi.com` | 9 |
| `nutmeg.online` | 7 |
| `phonex-wii-xing.jp` | 6 |
| `vvisions.com` | 6 |
| `clubpenguin.com` | 5 |
| `segaonline.jp` | 4 |
| `top.live` | 4 |
| `disneyis.com` | 3 |
| `gosredirector.online` | 3 |
| `kddi-mmbb.jp` | 3 |
| `transformersgame.com` | 3 |
| `aghq.net` | 2 |
| `co.jp` | 2 |
| `easports.com` | 2 |
| `guitarhero.com` | 2 |
| `netflix.com` | 2 |
| `newtrackandfield.net` | 2 |
| `nintendo-europe.com` | 2 |
| `tkool-online.jp` | 2 |
| `0006.online` | 1 |
| `akamai.com` | 1 |
| `american-sk8land.com` | 1 |
| `callofduty.com` | 1 |
| `dls.com` | 1 |
| `downhill-jam.com` | 1 |
| `gopets-ds.com` | 1 |
| `net.online` | 1 |
| `spielkind-online.de` | 1 |
| `spyro-wii-auth.live` | 1 |
| `thpgonline.com` | 1 |
| `ubisoft.org` | 1 |

## `demonware.net` (24)

Hosts: `cbgh-2012-wii-auth.dev.demonware.net`, `cbgh-2012-wii-lobby.dev.demonware.net`, `cod4-wii-dev.lobby.v190.demonware.net`, `cod4-wii.auth190.mmp3.demonware.net`, `cod5-wii-nintendoauth.auth.mmp3.demonware.net`, `cod5-wii.lsg.mmp3.demonware.net`, `cod7-wii-auth-dw.prod.demonware.net`, `cod7-wii-lobby-dw.prod.demonware.net`, `dev.mmp3.demonware.net`, `djhero-profanity-wii-auth-mmp3.demonware.net`, `djhero2-w`, `djhero2-wii-auth-eu-mmp3.demonware.net`, `djhero2-wii-auth-us-mmp3.demonware.net`, `djhero2-wii-lsg-eu-cert.mmp3.demonware.net`, `djhero2-wii-lsg-eu-dev.mmp3.demonware.net`, `djhero2-wii-lsg-eu-live.mmp3.demonware.net`, `djhero2-wii-lsg-us-cert.mmp3.demonware.net`, `djhero2-wii-lsg-us-dev.mmp3.demonware.net`, `gh4-wii-live.auth.mmp3.demonware.net`, `gh4-wii-live.lsg.mmp3.demonware.net`, `gh4-wii-xp2-live.lsg.mmp3.demonware.net`, `gh4-wii-xp2.auth.mmp3.demonware.net`, `iface.ghwt.guitarhero.com`, `iface.hits.guitarhero.com`, `iface.metallica.guitarhero.com`, `iface.vanhalen.aghq.net`, `jb-wii.auth.mmp3.demonware.net`, `jb-wii.lsg.mmp3.demonware.net`, `jb2010-wii-live.auth.mmp3.demonware.net`, `jb2010-wii-live.lsg.mmp3.demonware.net`, `jmw3-stun.us.demonware.net`, `live.mmp3.demonware.net`, `mw3-stun.eu.demonware.net`, `mw3-stun.us.demonware.net`, `mw3-wii-auth.prod.demonware.net`, `mw3-wii-lsg.prod.demonware.net`, `pstun.eu.demonware.net`, `skyshd-console-auth.prod.demonware.net`, `skyshd-console-lobby.prod.demonware.net`, `skysw-wii-auth.prod.demonware.net`, `skysw-wii-lobby.prod.demonware.net`, `ssc-wii-auth.prod.demonware.net`, `ssc-wii-lobby.prod.demonware.net`, `stun.au.demonware.net`, `stun.eu.demonware.net`, `stun.jp.demonware.net`, `stun.us.demonware.net`, `top-shot-arcade-wii-auth.live`, `top-shot-arcade-wii-auth.live.demonware.net`, `top-shot-arcade-wii-lobby.live`, `top-shot-arcade-wii-lobby.live.demonware.net`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | 007 - Nagusame no Houshuu | 1 | yes |  | `cod2master.activision.com` |
| wii | 007 - Quantum of Solace | 2 | yes |  | `cod2master.activision.com` |
| wii | Band Hero | 2 | yes |  |  |
| wii | Cabela's Big Game Hunter 2012 | 2 |  |  |  |
| wii | Call of Duty - Black Ops | 6 | yes |  |  |
| wii | Call of Duty - Black Ops (UK) | 1 | yes |  |  |
| wii | Call of Duty - Modern Warfare - Reflex | 4 | yes |  |  |
| wii | Call of Duty - Modern Warfare 3 | 7 | yes |  |  |
| wii | Call of Duty - World at War | 6 | yes |  |  |
| wii | DJ Hero | 2 | yes |  | `cdn.wii.djhero.com` |
| wii | DJ Hero 2 | 2 | yes |  |  |
| wii | GoldenEye 007 | 3 | yes |  |  |
| wii | Guitar Hero - Greatest Hits | 1 | yes |  |  |
| wii | Guitar Hero - Metallica | 2 | yes |  |  |
| wii | Guitar Hero - Smash Hits | 1 | yes |  |  |
| wii | Guitar Hero - Van Halen | 2 | yes |  |  |
| wii | Guitar Hero - Warriors of Rock | 2 | yes |  |  |
| wii | Guitar Hero 5 | 2 | yes |  |  |
| wii | Guitar Hero World Tour | 2 | yes |  |  |
| wii | Skylanders - SuperChargers Racing | 2 | yes |  |  |
| wii | Skylanders - Swap Force | 8 | yes |  |  |
| wii | Skylanders - Swap Force (Latin America) | 1 | yes |  |  |
| wii | Skylanders - Swap Force (Scandinavia) | 1 | yes |  |  |
| wii | Top Shot Arcade | 1 | yes |  |  |

## `pokemon-gl.com` (24)

Hosts: `de-ds.pokemon-gl.com`, `ds.pokemon-gl.com`, `en-ds.pokemon-gl.com`, `es-ds.pokemon-gl.com`, `fr-ds.pokemon-gl.com`, `it-ds.pokemon-gl.com`, `ko-ds.pokemon-gl.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Pocket Monsters - Black | 2 | yes | yes |  |
| ds | Pocket Monsters - Black 2 | 2 | yes | yes |  |
| ds | Pocket Monsters - White | 2 | yes | yes |  |
| ds | Pocket Monsters - White 2 | 2 | yes | yes |  |
| ds | Pokemon - Black Version | 1 | yes | yes |  |
| ds | Pokemon - Black Version 2 | 1 | yes | yes |  |
| ds | Pokemon - Edicion Blanca | 1 | yes | yes |  |
| ds | Pokemon - Edicion Blanca 2 | 1 | yes | yes |  |
| ds | Pokemon - Edicion Negra | 1 | yes | yes |  |
| ds | Pokemon - Edicion Negra 2 | 1 | yes | yes |  |
| ds | Pokemon - Schwarze Edition | 1 | yes | yes |  |
| ds | Pokemon - Schwarze Edition 2 | 1 | yes | yes |  |
| ds | Pokemon - Version Blanche | 1 | yes | yes |  |
| ds | Pokemon - Version Blanche 2 | 1 | yes | yes |  |
| ds | Pokemon - Version Noire | 1 | yes | yes |  |
| ds | Pokemon - Version Noire 2 | 1 | yes | yes |  |
| ds | Pokemon - Versione Bianca | 1 | yes | yes |  |
| ds | Pokemon - Versione Bianca 2 | 1 | yes | yes |  |
| ds | Pokemon - Versione Nera | 1 | yes | yes |  |
| ds | Pokemon - Versione Nera 2 | 1 | yes | yes |  |
| ds | Pokemon - Weisse Edition | 1 | yes | yes |  |
| ds | Pokemon - Weisse Edition 2 | 1 | yes | yes |  |
| ds | Pokemon - White Version | 1 | yes | yes |  |
| ds | Pokemon - White Version 2 | 1 | yes | yes |  |

## `ubisoft.com` (14)

Hosts: `tracking-wii-dance.ubisoft.com`, `wii-dance6-ws1.ubisoft.com`, `wii-dance6-ws2.ubisoft.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Just Dance 2014 | 2 | yes |  |  |
| wii | Just Dance 2015 | 2 | yes |  |  |
| wii | Just Dance 2016 | 2 | yes |  |  |
| wii | Just Dance 2017 | 2 | yes |  |  |
| wii | Just Dance 2018 | 2 | yes |  |  |
| wii | Just Dance 2019 | 4 |  |  |  |
| wii | Just Dance 2020 | 2 |  |  |  |
| wii | Just Dance 3 | 4 | yes |  |  |
| wii | Just Dance 3 (Best Buy) | 2 | yes |  |  |
| wii | Just Dance 3 (Special Edition) | 2 | yes |  |  |
| wii | Just Dance 3 (Target) | 2 | yes |  |  |
| wii | Just Dance 4 | 2 | yes |  |  |
| wii | Just Dance 4 (Special Edition) | 1 | yes |  |  |
| wii | Just Dance Wii 2 | 1 | yes |  |  |

## `square-enix.com` (12)

Hosts: `wf001.wifi.square-enix.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Dragon Quest IX - Hoshizora no Mamoribito | 1 | yes | yes |  |
| ds | Dragon Quest IX - Sentinels of the Starry Skies | 2 | yes | yes |  |
| ds | Dragon Quest Monsters - Joker | 3 | yes |  |  |
| ds | Dragon Quest Monsters - Joker 2 | 3 | yes |  |  |
| ds | Dragon Quest Monsters - Joker 2 - Professional | 1 | yes |  |  |
| ds | Final Fantasy Crystal Chronicles - Ring of Fates | 4 | yes |  |  |
| ds | Final Fantasy III | 3 | yes |  |  |
| ds | Heroes of Mana | 2 | yes |  |  |
| ds | Maji de Manabu - LEC de Ukaru - DS Gyouseishoshi | 1 | yes |  |  |
| ds | Maji de Manabu - LEC de Ukaru - DS Takuchi Tatemono Torihiki Shuninsha | 1 | yes |  |  |
| ds | Maji de Manabu - LEC de Ukaru - DS Takuchi Tatemono Torihiki Shuninsha - 2011 Nen & 2012 Nendo Ban | 1 | yes |  |  |
| ds | Seiken Densetsu - Heroes of Mana | 1 | yes |  |  |

## `ubi.com` (9)

Hosts: `cert-onlineconfigservice.ubi.com`, `onlineconfigservice.ubi.com`, `secure.ubi.com`, `static3.cdn.ubi.com`, `uat-onlineconfigservice.ubi.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Rabbids Go Home | 1 | yes |  |  |
| ds | Rabbids Go Home - A Comedy Adventure | 1 | yes |  |  |
| wii | Fit in Six | 1 |  |  |  |
| wii | Fit in Six - Karada o Kitaeru 6-tsu no Youso | 1 |  |  |  |
| wii | Just Dance - Disney Party | 2 | yes |  |  |
| wii | Just Dance Kids 2014 | 2 | yes |  |  |
| wii | My Fitness Coach - Club | 1 |  |  |  |
| wii | Rabbids Party - Time Travel | 1 | yes |  |  |
| wii | Raving Rabbids - Travel in Time | 2 | yes |  |  |

## `nutmeg.online` (7)

Hosts: `nutmeg.online`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | 2010 FIFA World Cup - Minami Africa Taikai | 1 | yes |  |  |
| wii | 2010 FIFA World Cup South Africa | 6 | yes |  |  |
| wii | FIFA 09 - All-Play | 8 | yes |  |  |
| wii | FIFA 10 | 7 | yes |  |  |
| wii | FIFA 10 - World Class Soccer | 1 | yes |  |  |
| wii | FIFA 11 | 2 | yes |  |  |
| wii | FIFA Soccer 11 | 1 | yes |  |  |

## `phonex-wii-xing.jp` (6)

Hosts: `ssl.phonex-wii-xing.jp`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| dsiware | Quiz Ongaki no Jikan | 1 | yes |  |  |
| wii | Karaoke Joysound | 1 | yes |  |  |
| wii | Karaoke Joysound Wii | 1 | yes |  |  |
| wii | Karaoke Joysound Wii DX | 1 | yes |  |  |
| wii | Karaoke Joysound Wii Super DX - Hitori de Minna de Utai Houdai! | 1 | yes |  |  |
| wiiware | Karaoke Joysound Wii (WiiWare) | 2 | yes |  |  |

## `vvisions.com` (6)

Hosts: `ignition.vvisions.com`, `sky2-wii-auth.prod.demonware.net`, `sky2-wii-lobby.prod.demonware.net`, `sky2014-wii-auth.prod.demonware.net`, `sky2014-wii-lobby.prod.demonware.net`, `spyro-wii-auth.live`, `spyro-wii-auth.live.demonware.net`, `spyro-wii-auth.prod.demonware.net`, `spyro-wii-lobby.live`, `spyro-wii-lobby.live.demonware.net`, `spyro-wii-lobby.prod.demonware.net`, `stun.au.demonware.net`, `stun.eu.demonware.net`, `stun.jp.demonware.net`, `stun.us.demonware.net`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Skylanders - Giants | 4 | yes |  |  |
| wii | Skylanders - Giants (Scandinavia) | 1 | yes |  |  |
| wii | Skylanders - Spyro's Adventure | 7 | yes |  |  |
| wii | Skylanders - Trap Team | 8 | yes |  |  |
| wii | Skylanders - Trap Team (Latin America) | 1 | yes |  |  |
| wii | Skylanders - Trap Team (Scandinavia) | 2 | yes |  |  |

## `clubpenguin.com` (5)

Hosts: `console.clubpenguin.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Club Penguin - Cuerpo de Pinguinos de Elite | 1 | yes |  | `certificates.godaddy.com` |
| ds | Club Penguin - Elite Penguin Force | 6 | yes |  | `certificates.godaddy.com` |
| ds | Club Penguin - EPF - Herbert's Revenge | 2 | yes |  |  |
| ds | Club Penguin - Force d'Elite | 1 | yes |  |  |
| wii | Disney Club Penguin - Game Day! | 3 | yes |  | `www.public-trust.com` |

## `segaonline.jp` (4)

Hosts: `fds.segaonline.jp`, `fds2.segaonline.jp`, `shiren3wii.segaonline.jp`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Fushigi no Dungeon - Fuurai no Shiren DS | 1 | yes |  |  |
| ds | Fushigi no Dungeon - Fuurai no Shiren DS 2 - Sabaku no Majou | 1 | yes |  |  |
| ds | Mystery Dungeon - Shiren the Wanderer | 2 | yes |  |  |
| wii | Fushigi no Dungeon - Fuurai no Shiren 3 - Karakuri Yashiki no Nemurihime | 1 | yes | yes |  |

## `top.live` (4)

Hosts: `objects.top.live`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | I Love Dogs - My Cute Puppies | 1 |  |  |  |
| ds | I Love Horses | 4 |  |  |  |
| ds | I Love Horses (YWDZ) | 2 |  |  |  |
| ds | I Love Puppies | 1 |  |  |  |

## `disneyis.com` (3)

Hosts: `title.disneyis.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Disney-Pixar Arabalar 2 | 1 |  |  |  |
| wii | Disney-Pixar Cars 2 | 4 | yes |  |  |
| wii | Disney-Pixar Cars 2 (Scandinavia) | 1 | yes |  |  |

## `gosredirector.online` (3)

Hosts: `gosredirector.online`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Tiger Woods PGA Tour 10 | 3 | yes |  |  |
| wii | Tiger Woods PGA Tour 11 | 2 | yes |  |  |
| wii | Tiger Woods PGA Tour 12 | 2 | yes |  |  |

## `kddi-mmbb.jp` (3)

Hosts: `www11.kddi-mmbb.jp`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Samurai Shodown Anthology | 2 |  |  |  |
| wii | Samurai Spirits - 6beonui Seungbu | 1 |  |  |  |
| wii | Samurai Spirits - Rokuban Shoubu | 1 |  |  |  |

## `transformersgame.com` (3)

Hosts: `iface.ds.transformersgame.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Transformers - Autobots | 10 | yes |  | `www.vvisions.com` |
| ds | Transformers - Autobots (United Kingdom) | 2 | yes |  | `www.vvisions.com` |
| ds | Transformers - Decepticons | 9 | yes |  | `www.vvisions.com` |

## `aghq.net` (2)

Hosts: `iface.tf2.aghq.net`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Transformers - Revenge of the Fallen - Autobots Version | 3 | yes |  | `www.vvisions.com` |
| ds | Transformers - Revenge of the Fallen - Decepticons Version | 3 | yes |  | `www.vvisions.com` |

## `co.jp` (2)

Hosts: `mmh-t1-opn01.mmh-service.capcom.co.jp`, `mmh-t1-opn03.mmh-service.capcom.co.jp`, `mmh-t1-opn04.mmh-service.capcom.co.jp`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Monster Hunter G | 1 | yes |  | `mh.capcom.co.jp`, `oyakodon.eng.capcom.co.jp`, `tendon.eng.capcom.co.jp` |
| wii | Monster Hunter Tri | 2 | yes |  | `mh.capcom.co.jp` |

## `easports.com` (2)

Hosts: `cdn.config.easports.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | EA Sports Active - NFL Training Camp | 1 | yes |  | `www.easportsactive.com` |
| wii | EA Sports Active 2 - Personal Trainer | 2 | yes |  | `www.easportsactive.com` |

## `guitarhero.com` (2)

Hosts: `iface.aerosmith.guitarhero.com`, `iface.gh3.guitarhero.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Guitar Hero - Aerosmith | 3 | yes |  |  |
| wii | Guitar Hero III - Legends of Rock | 6 | yes |  |  |

## `netflix.com` (2)

Hosts: `api-global.netflix.com`, `api-nccp.netflix.com`, `api.netflix.com`, `config.text.bowsererrorpage.de`, `config.text.bowsererrorpage.fr`, `config.text.bowsererrorpage.uk`, `htmltvui-api.netflix.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| channel | Netflix | 7 | yes |  | `cdn-0.nflximg.com`, `customerevents.netflix.com`, `localcontrol.netflix.com`, `moviecontrol.netflix.com`, `ncds.netflix.com`, `nintendo.nccp.netflix.com`, `nmtracking.n` |
| wii | Netflix | 2 | yes |  | `keyplatform2.netflix.com`, `moviecontrol.netflix.com`, `www.netflix.com` |

## `newtrackandfield.net` (2)

Hosts: `iface.newtrackandfield.net`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | New International Hyper Sports DS | 1 | yes |  | `jackson.aghq.net` |
| ds | New International Track & Field | 3 | yes |  | `jackson.aghq.net` |

## `nintendo-europe.com` (2)

Hosts: `nzone001.nintendo-europe.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Nintendo Zone Wireless Distribution Box DS Card (Wi-Fi Kiosk) | 2 | yes |  |  |
| dsiware | Nintendo Zone | 4 | yes |  |  |

## `tkool-online.jp` (2)

Hosts: `ds-p.tkool-online.jp`, `secure.tkool-online.jp`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | RPG Tsukuru DS | 1 | yes | yes |  |
| ds | RPG Tsukuru DS+ - Create The New World | 1 | yes | yes |  |

## `0006.online` (1)

Hosts: `dwarf.0006.online`, `line.online`, `mmh-t1-opn02.mmh-service.capcom.co.jp`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Monster Hunter 3 tri- | 1 | yes |  | `dwarf.0006.net`, `dwarf.0007.com`, `dwarf.0007.net`, `mh.capcom.co.jp` |

## `akamai.com` (1)

Hosts: `nsnintendo.download.akamai.com`, `nsnintendo2.download.akamai.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| channel | Nintendo Channel | 17 |  |  | `a248.e.akamai.net` |

## `american-sk8land.com` (1)

Hosts: `eu.iface.american-sk8land.com`, `us.iface.american-sk8land.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Tony Hawk's American Sk8land | 2 | yes |  | `www.american-sk8land.com`, `www.thunderlords.com` |

## `callofduty.com` (1)

Hosts: `iface.ds.cod5.callofduty.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Call of Duty - World at War | 3 | yes |  |  |

## `dls.com` (1)

Hosts: `ato.dls.com`, `nyo.dls.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Gakken DS - Shin TOEIC Test Kanzen Kouryaku | 2 |  |  |  |

## `downhill-jam.com` (1)

Hosts: `iface.ds.downhill-jam.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Tony Hawk's Downhill Jam | 2 | yes |  | `www.vvisions.com` |

## `gopets-ds.com` (1)

Hosts: `iface.gopets-ds.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | GoPets - Vacation Island! | 1 | yes |  |  |

## `net.online` (1)

Hosts: `net.online`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Worms - Battle Islands | 2 | yes | yes |  |

## `spielkind-online.de` (1)

Hosts: `www.spielkind-online.de`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Schlag den Raab | 1 |  |  |  |

## `spyro-wii-auth.live` (1)

Hosts: `spyro-wii-auth.live`, `spyro-wii-auth.live.demonware.net`, `spyro-wii-lobby.live`, `spyro-wii-lobby.live.demonware.net`, `stun.au.demonware.net`, `stun.eu.demonware.net`, `stun.jp.demonware.net`, `stun.us.demonware.net`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | Skylanders - Spyro's Adventure (Scandinavia) | 3 | yes |  |  |

## `thpgonline.com` (1)

Hosts: `iface.ds.thpgonline.com`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| ds | Tony Hawk's Proving Ground | 2 | yes |  | `www.vvisions.com` |

## `ubisoft.org` (1)

Hosts: `mdc-web-tomcat17.ubisoft.org`

| Platform | Game | Regions | WFC | DLS1 | Other URLs |
|---|---|---|---|---|---|
| wii | NCIS - Based on the TV Series | 1 |  |  |  |

## Second pass: games the first filter missed

The first pass dropped hosts that did not look like a game server. Re-reading every host in the dumps (minus certificate, middleware and
website noise) adds these. Same caveat: a hostname is a lead, not proof the game still talks to it.

| Platform | Game | Host(s) |
|---|---|---|
| wii | Boom Blox Bash Party (level sharing; also uses WFC) | `bbxserver.ea.com`, `bbxserver.foci.com` |
| wii | Line Rider Freestyle / Line Rider 2: Unbound | `wii.linerider.com` |
| ds | Line Rider Freestyle / Line Rider 2: Unbound | `ds.linerider.com` |
| ds | TouchMaster / TouchMaster Connect / TouchMaster 4 Connect | `ds.touchmastergame.com`, `secure.touchmasterconnect.com` |
| ds | N+ | `nplus.prod.silverbirchstudios.com` |
| wii | NBA 2K10 / NBA 2K11 | `nba2k10wii.2ksports.com` |
| wii | NHL 2K10 / NHL 2K11 | `nhl2k10wii.2ksports.com` |
| wii | UFC Personal Trainer | `ufctma2.heavy-iron.com` |
| wii | Greg Hastings Paintball 2 / Wild Earth: African Safari | `redirect.superxstudios.com`, `update.superxstudios.com` |
| wii | LEGO Batman 2 / Harry Potter Years 5-7 / Pirates of the Caribbean / The Lord of the Rings | `ukknulp-iportal.intl.warnerbros.com` |
| wii | U-Sing / U-Sing 2 (song downloads) | `usingdownload.mindscape.com` |
| wii | Jikkyou Powerful Pro Yakyuu Wii (2012) | `pawa14auth.pawapuro.konami.jp`, `pawa14gm.pawapuro.konami.jp` |
| wii | Tales of Graces (Japan) | `tog.talesweb.com`, `tog-confirm.talesweb.com`, `namco-talesstudio.co.jp` |
| wii | Monster Hunter G / 3 tri- / Tri | `mmh-t1-opn01..04.mmh-service.capcom.co.jp` |
| wii | Minna no Theater Wii | `wii.theaterwii.jp` |
| wiiware | MotoHeroz (already in yawfc) | `gs1.motoheroz.com` |
| wii | Guitar Hero (Aerosmith, III, World Tour, Metallica, Greatest Hits, Van Halen) | `iface.*.guitarhero.com`, `iface.vanhalen.aghq.net`, `gh4-wii-*.mmp3.demonware.net` |
| wii | DJ Hero / DJ Hero 2 | `djhero*.mmp3.demonware.net` |
| wii | GoldenEye 007 / 007 Blood Stone / Quantum of Solace | `jb*.mmp3.demonware.net` |
| wii | Call of Duty: Modern Warfare 3 / Black Ops | `mw3-*.demonware.net`, `cod7-wii-*.demonware.net` |
| wii | Cabela's Big Game Hunter 2012, Top Shot Arcade, Skylanders (Spyro, Giants, Swap Force, Trap Team, SuperChargers) | `*.prod.demonware.net`, `*.live.demonware.net` |
| ds | Shiren 4 and 5 (DS) | `fds3.chunsoft.co.jp`, `shiren5.chunsoft.co.jp` |
| ds | Katekyoo Hitman Reborn! DS | `ds.takaratomy.co.jp` |
| ds | Quiz Magic Academy DS | `www.konami.jp` |
| ds | Sankei Sports Wi-Fi Baken Yosou Ryoku Training: Umania | `umania.umanity.jp` |
| ds | Gaitame Baibai Trainer: Kabutore FX | `trade.virtualfx.jp`, `stg2.virtualfx.jp` |
| ds | Moshi Monsters: Katsuma Unleashed | `www.moshimonsters.com` |
| ds | Konductra | `secure.konductra.com` |
| wii | Winning Post World / 2010 | `www.gamecity.ne.jp` |
| wii | Takt of Magic | `taito.co.jp` |
| dsiware | Flipnote Studio / Ugoku Memochou | `*.hatena.ne.jp`, `flipnote.hatena.com` |
| dsiware | Nintendo 3DS Transfer Tool, iQue DSi Shop | `t.shop.shenqudigital.com` |

## Revival status (checked December 2026)

Method: each of the 155 hosts above was resolved against Wiimmfi (`178.62.43.212`), AltWFC (`172.104.88.237`), Sudomemo (`104.248.0.110`),
the Call of Duty revival (`67.222.156.250`) and DIY-Fi (`3.22.166.69`, since moved to `64.177.115.52`), and compared with public DNS. A revival that serves a host answers with
its own address; the others just forward. A revival that needs no DNS (Black Ops, MW3) cannot show up this way. WiiLink WFC and the Rock Band 3 DNS did not answer, so they are not covered. A public name that
resolves is not proof the server works (`wf001.wifi.square-enix.com` still resolves, but nothing listens on 80/443).

| Server | Games | Revival found |
|---|---|---|
| `*.pokemon-gl.com` | Pokemon Black/White, Black 2/White 2 (24 builds) | Wiimmfi and AltWFC DNS both point it at their own servers (Dream World restoration is also a Project Pokemon effort) |
| `*.hatena.ne.jp`, `flipnote.hatena.com` | Flipnote Studio, Ugoku Memochou | RexiMemo (`141.147.76.115`) |
| Demonware, Call of Duty | Call of Duty: World at War, Modern Warfare Reflex Edition | Other people's revival; needs its DNS (`67.222.156.250`, already a `gameRoutes` entry) |
| Demonware, Call of Duty | Call of Duty: Black Ops, Modern Warfare 3 | Other people's revivals (codn.live, codw.online) that need no DNS, so no route is needed |
| `bbxserver.ea.com` (`bbxserver.foci.com` is the test host) | Boom Blox Bash Party | yawfc (`boomblox/`, a Go port of geigerowl's `bbxserver`); no host is hijacked by any DNS above |
| Capcom `mmh-service` | Monster Hunter G, 3 tri-, Tri | MH3SP (`sepalani/MH3SP`), DNS based, incomplete |
| `gs1.motoheroz.com` | MotoHeroz | yawfc (`moto/`) |
| `*.demonware.net`, not Call of Duty | Skylanders, Guitar Hero, DJ Hero, GoldenEye, Cabela's, Top Shot Arcade | none of the DNS servers above answers them |
| `wf001.wifi.square-enix.com` | Dragon Quest IX (DLS1, `https://wf001.../download`) | yawfc answers the host with its DLS1 handler (Billy has 2-3 files per DQ9 region). The other 11 Square Enix games use it as their Square Enix server (the Final Fantasy III code sets port 1004); the DNS sends it to DIY-Fi except for consoles logged in to Dragon Quest IX |
| everything else | Sega `segaonline.jp`, Chunsoft, Club Penguin, Transformers, Tony Hawk, Ubisoft, EA (FIFA, Tiger Woods), Konami, Namco, 2K, Warner, TouchMaster, Line Rider, N+, ... | none found |

Hosts ending `.online` / `.live` (`nutmeg.online`, `gosredirector.online`, `0006.online`, `net.online`, `spyro-wii-auth.live`, `top-shot-arcade-wii-*.live`)
do not resolve publicly or on any revival above; they look like strings patched in by someone, but I found no running server behind them.
