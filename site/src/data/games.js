// Games YAWFC serves itself come from the README table; routed games mirror <gameRoutes> in the live config.xml.
// Games whose revival patches the disc to its own servers need no route; their note says so.
export const servers = {
  yawfc: 'YAWFC',
  altwfc: 'AltWFC',
  wiilink: 'WiiLink WFC',
  diyfi: 'DIY-Fi',
  sudomemo: 'Sudomemo',
  reeos: 'SkyTemple',
  pokewii: 'PokéWii',
  codwii: 'WaW Online',
  codn: 'codn.live',
  codw: 'codw.online',
  gocentral: 'GoCentral',
  mh3sp: 'MH3SP',
  ge007: 'GoldenEye Wii',
};

export const serverLinks = {
  codwii: 'https://github.com/primetime43/waw-crossplay-guide',
  gocentral: 'https://rbenhanced.rocks/',
  diyfi: 'https://diy-fi.net/',
  altwfc: 'https://github.com/barronwaffles/dwc_network_server_emulator',
  wiilink: 'https://wfc.wiilink24.com/',
  pokewii: 'https://rescue.pokewii.net/',
  reeos: 'http://wfc.skytemple.org/', // the site does not answer over HTTPS
  wiimmfi: 'https://wiimmfi.de/', // no game is routed to Wiimmfi yet; used once its games are listed
};

export const games = [
  { name: 'And-Kensaku', platform: 'Wii', server: 'yawfc', status: 'working', note: 'English quiz update' },
  { name: 'Animal Crossing: Wild World', platform: 'DS', server: 'yawfc', status: 'working', note: "Nintendo's letters" },
  { name: 'Boom Blox Bash Party', platform: 'Wii', server: 'yawfc', status: 'untested', note: 'Level sharing' },
  { name: 'Fishing Resort', platform: 'Wii', server: 'yawfc', status: 'untested', note: 'Bonus fish' },
  { name: 'Guinness World Records: The Video Game', platform: 'DS', server: 'yawfc', status: 'working', note: 'Online record boards' },
  { name: 'Guinness World Records: The Video Game', platform: 'Wii', server: 'yawfc', status: 'working', note: 'Online record boards' },
  { name: 'Jam with the Band', platform: 'DS', server: 'yawfc', status: 'working', note: 'European version, needs a patch' },
  { name: 'Mario vs. Donkey Kong: March of the Minis', platform: 'DS', server: 'yawfc', status: 'working', note: 'Level sharing' },
  { name: 'Mario vs. Donkey Kong: Mini-Land Mayhem!', platform: 'DS', server: 'yawfc', status: 'working', note: 'Level sharing' },
  { name: 'Mario vs. Donkey Kong: Minis March Again!', platform: 'DSiWare', server: 'yawfc', status: 'working', note: 'Level sharing' },
  { name: 'Metal Torrent', platform: 'DSiWare', server: 'yawfc', status: 'working', note: 'Rankings and replays, needs a NoSSL patch' },
  { name: 'MotoHeroz', platform: 'WiiWare', server: 'yawfc', status: 'working', note: 'Events, leaderboards and ghosts' },
  { name: 'Personal Trainer: Walking', platform: 'DS', server: 'yawfc', status: 'working', note: 'Rankings and the journey to Neptune' },
  { name: 'Petz: Dogz Talent Show, Hamsterz Superstars and Nursery', platform: 'DS', server: 'yawfc', status: 'partial', note: "Connects, but the features tied to the Petz website don't work yet" },
  { name: 'Pokémon Mystery Dungeon: Adventure Squad', platform: 'WiiWare', server: 'pokewii', status: 'routed', note: 'Radiant, Wildfire and Tempest' },
  { name: 'Rabbids Channel', platform: 'Wii', server: 'yawfc', status: 'untested' },
  { name: 'Raving Rabbids: Travel in Time', platform: 'Wii', server: 'yawfc', status: 'untested', note: 'Login only for now' },
  { name: 'Spectrobes: Origins', platform: 'Wii', server: 'yawfc', status: 'working' },
  { name: 'Style Savvy', platform: 'DS', server: 'yawfc', status: 'working', note: 'Online shop sharing' },
  { name: 'TV Show King 2', platform: 'WiiWare', server: 'yawfc', status: 'untested', note: 'Custom question packs, needs a patched WAD' },
  { name: 'WarioWare: D.I.Y.', platform: 'DS', server: 'diyfi', status: 'routed' },
  { name: 'WarioWare: D.I.Y. Showcase', platform: 'WiiWare', server: 'diyfi', status: 'routed', note: 'Downloads' },
  { name: 'Grand Theft Auto: Chinatown Wars', platform: 'DS', server: 'altwfc', status: 'routed' },
  { name: 'Jump Ultimate Stars', platform: 'DS', server: 'altwfc', status: 'routed' },
  { name: 'Mega Man Star Force', platform: 'DS', server: 'altwfc', status: 'routed', note: 'Pegasus, Leo and Dragon' },
  { name: 'Mega Man Star Force 2', platform: 'DS', server: 'altwfc', status: 'routed', note: 'Zerker x Ninja and Zerker x Saurian' },
  { name: 'Ultimate Mortal Kombat', platform: 'DS', server: 'wiilink', status: 'routed' },
  { name: 'Pokémon Mystery Dungeon: Explorers of Time and Darkness', platform: 'DS', server: 'reeos', status: 'routed' },
  { name: 'Pokémon Mystery Dungeon: Explorers of Sky', platform: 'DS', server: 'reeos', status: 'routed' },
  { name: 'Call of Duty: World at War', platform: 'Wii', server: 'codwii', status: 'routed' },
  { name: 'Call of Duty: Modern Warfare: Reflex Edition', platform: 'Wii', server: 'codwii', status: 'routed' },
  { name: 'Call of Duty: Black Ops', platform: 'Wii', server: 'codn', status: 'routed', note: "Needs the revival's patch, works with any DNS" },
  { name: 'Call of Duty: Modern Warfare 3', platform: 'Wii', server: 'codw', status: 'routed', note: "Needs the revival's patch, works with any DNS" },
  { name: 'GoldenEye 007', platform: 'Wii', server: 'ge007', status: 'routed', note: "Needs the revival's patch, works with any DNS" },
  { name: 'Monster Hunter Tri', platform: 'Wii', server: 'mh3sp', status: 'routed', note: "Needs the revival's patch, works with any DNS" },
  { name: 'Rock Band 3', platform: 'Wii', server: 'gocentral', status: 'routed' },
  { name: 'Flipnote Studio', platform: 'DSiWare', server: 'sudomemo', status: 'routed' },
].sort((a, b) => a.name.localeCompare(b.name));

export const statusLabel = { working: 'Working', partial: 'Partial', untested: 'Untested', routed: 'Routed' };
