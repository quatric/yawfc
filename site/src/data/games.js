// Games YAWFC serves itself come from the README table; routed games mirror <gameRoutes> in the live config.xml.
// `regions` are GameTDB's region names and `ids` the game ID prefixes (three characters); tools/gen_site_games.py skips Wiimmfi's
// entries for those IDs. Wiimmfi's own games are in wiimmfi-games.js, which that script writes.
// Games whose revival patches the disc to its own servers need no route; their note says so.
// An optional `link` (a game's community or info page) shows as an "i" icon next to its name. Wiimmfi games that carry a
// note or a link are listed here too (with their `ids`), so regenerating wiimmfi-games.js leaves them as they are.
export const servers = {
  yawfc: 'YAWFC',
  altwfc: 'AltWFC',
  wiilink: 'WiiLink WFC',
  diyfi: 'DIY-Fi',
  reximemo: 'RexiMemo',
  reeos: 'SkyTemple',
  pokewii: 'PokéWii',
  codwii: 'WaW Online',
  codn: 'codn.live',
  codw: 'codw.online',
  gocentral: 'GoCentral',
  mh3sp: 'MH3SP',
  ge007: 'GoldenEye Wii',
  wiimmfi: 'Wiimmfi',
  fossil: 'Fossil Fighters',
  moh2: 'MoH Heroes 2 server',
};

export const serverLinks = {
  codwii: 'https://github.com/primetime43/waw-crossplay-guide',
  gocentral: 'https://rbenhanced.rocks/',
  diyfi: 'https://diy-fi.net/',
  reximemo: 'https://reximemo.net/',
  altwfc: 'https://github.com/barronwaffles/dwc_network_server_emulator',
  wiilink: 'https://wfc.wiilink24.com/',
  pokewii: 'https://rescue.pokewii.net/',
  reeos: 'http://wfc.skytemple.org/', // the site does not answer over HTTPS
  wiimmfi: 'https://wiimmfi.de/',
  codn: 'https://codn.live/',
  codw: 'https://codw.online/',
  ge007: 'https://discord.gg/uhPxkkAjSC',
  fossil: 'https://discord.gg/Qrtjxj4',
};

export const games = [
  { name: 'And-Kensaku', platform: 'Wii', server: 'yawfc', status: 'working', note: 'English quiz update', regions: ['Japan'], ids: ['RK3'] },
  { name: 'Animal Crossing: Wild World', platform: 'DS', server: 'yawfc', status: 'working', note: "In-game letters from Nintendo", link: 'https://discord.gg/qQsSMwH', regions: ['Europe', 'Japan', 'Korea', 'USA'], ids: ['ADM'] },
  { name: 'Battalion Wars 2', platform: 'Wii', server: 'wiimmfi', status: 'working', note: 'We recommend using their server. Requires a patch', link: 'https://battalionwars.online/', regions: ['USA'], ids: ['RBW'] },
  { name: 'Blast Works: Build, Trade, Destroy', platform: 'Wii', server: 'yawfc', status: 'unconfirmed', note: 'Edit-data depot', regions: ['Europe', 'USA'], ids: ['RBR'] },
  { name: 'Boom Blox Bash Party', platform: 'Wii', server: 'yawfc', status: 'unconfirmed', note: 'Level sharing', regions: ['Europe', 'USA'], ids: ['RYB'] },
  { name: 'Fishing Resort', platform: 'Wii', server: 'yawfc', status: 'unconfirmed', note: 'Bonus fish', regions: ['Japan', 'USA'], ids: ['SFV', 'S22'] },
  { name: 'Fossil Fighters Champions', platform: 'DS', server: 'fossil', status: 'unconfirmed', note: 'Game is region locked', regions: ['Japan', 'USA'], ids: ['VDE'] },
  { name: 'Guinness World Records: The Video Game', platform: 'DS', server: 'yawfc', status: 'working', note: 'Online record boards', regions: ['Europe', 'USA'], ids: ['CGN'] },
  { name: 'Guinness World Records: The Video Game', platform: 'Wii', server: 'yawfc', status: 'working', note: 'Online record boards', regions: ['Europe', 'USA'], ids: ['RG5'] },
  { name: 'Jam with the Band', platform: 'DS', server: 'yawfc', status: 'working', note: 'Needs a cheat code: European 0215B6C8 E1A00000, Japanese Rev 0 0214ABAC E1A00000, Japanese Rev 1 0214AC2C E1A00000', regions: ['Europe', 'Japan', 'USA'], ids: ['UXB', 'AXB'] },
  { name: 'Wii Music', platform: 'Wii', server: 'yawfc', status: 'working', mail: true, note: 'Videos by mail; needs WiiLink as well as the DNS', link: 'https://wiimusic.quatricsoftware.com/connect/', regions: ['Europe', 'Japan', 'Korea', 'USA'], ids: ['R64'] },
  { name: 'Mario vs. Donkey Kong: March of the Minis', platform: 'DS', server: 'yawfc', status: 'working', note: 'Level sharing', regions: ['Europe', 'Japan', 'USA'], ids: ['AMQ'] },
  { name: 'Mario vs. Donkey Kong: Mini-Land Mayhem!', platform: 'DS', server: 'yawfc', status: 'working', note: 'Level sharing. Needs a WfcPatcher or WfcReplay patch', regions: ['Europe', 'Japan', 'USA'], ids: ['V9A', 'V2G'] },
  { name: 'Mario vs. Donkey Kong: Minis March Again!', platform: 'DSiWare', server: 'yawfc', status: 'working', note: 'Level sharing', regions: ['Europe', 'USA'], ids: ['KDM'] },
  { name: 'Nintendo Video', platform: '3DS', server: 'yawfc', status: 'working', note: 'Rotating archived episodes.', regions: ['Europe', 'Japan', 'USA'], ids: [] },
  { name: 'Mario Kart Channel', platform: 'Wii', server: 'yawfc', status: 'unconfirmed', note: 'Top 10 rankings and friend records, needs the RiiConnect24 patch', regions: ['Europe', 'Japan', 'Korea', 'USA'], ids: [] },
  { name: 'Metal Torrent', platform: 'DSiWare', server: 'yawfc', status: 'working', note: 'Rankings and replays, needs a NoSSL patch', regions: ['Europe', 'USA'], ids: ['K59'] },
  { name: 'MotoHeroz', platform: 'WiiWare', server: 'yawfc', status: 'working', note: 'Events, leaderboards and ghosts', regions: ['Europe', 'USA'], ids: ['WAJ'] },
  { name: 'Personal Trainer: Cooking', platform: 'DS', server: 'yawfc', status: 'working', note: 'Popular dish ranking, Japanese version only', regions: ['Japan'], ids: ['CNV'] },
  { name: 'Personal Trainer: Walking', platform: 'DS', server: 'yawfc', status: 'working', note: 'Rankings and the journey to Neptune', regions: ['Europe', 'Japan', 'USA'], ids: ['IMW'] },
  { name: 'Petz: Dogz Talent Show, Hamsterz Superstars and Nursery', platform: 'DS', server: 'yawfc', status: 'partial', note: "Connects, but the features tied to the Petz website don't work yet", regions: ['Europe', 'USA'], ids: ['BDZ', 'BHZ', 'BNR'] },
  { name: 'Pokémon Mystery Dungeon: Adventure Squad', platform: 'WiiWare', server: 'pokewii', status: 'unconfirmed', note: 'Radiant, Wildfire and Tempest', regions: ['Japan'], ids: ['WPA', 'WPF', 'WPH'] },
  { name: 'Rabbids Channel', platform: 'Wii', server: 'yawfc', status: 'unconfirmed', regions: ['Europe', 'Japan', 'USA'], ids: ['RGW'] },
  { name: 'Raving Rabbids: Travel in Time', platform: 'Wii', server: 'yawfc', status: 'unconfirmed', note: 'Login only for now', regions: ['Europe', 'Japan', 'USA'], ids: ['SR4'] },
  { name: 'Spectrobes: Origins', platform: 'Wii', server: 'yawfc', status: 'working', regions: ['Europe', 'Japan', 'USA'], ids: ['RXX'] },
  { name: 'Style Savvy', platform: 'DS', server: 'yawfc', status: 'working', note: 'Online shop sharing', regions: ['Europe', 'Japan', 'Korea', 'USA'], ids: ['AZL'] },
  { name: 'TV Show King 2', platform: 'WiiWare', server: 'yawfc', status: 'working', note: 'Custom question packs, needs a patched WAD', link: 'https://forum.wii-homebrew.com/index.php?page=Thread&postID=636534', regions: ['Europe', 'USA'], ids: ['WTK'] },
  { name: 'WarioWare: D.I.Y.', platform: 'DS', server: 'diyfi', status: 'working', link: 'https://diy.tvc-16.science/', regions: ['Europe', 'Japan', 'USA'], ids: ['UOR'] },
  { name: 'WarioWare: D.I.Y. Showcase', platform: 'WiiWare', server: 'diyfi', status: 'working', note: 'Downloads', link: 'https://diy.tvc-16.science/', regions: ['Europe', 'Japan', 'USA'], ids: ['WA4'] },
  { name: 'Dragon Quest IX: Sentinels of the Starry Skies', platform: 'DS', server: 'yawfc', status: 'unconfirmed', note: 'Downloads, needs a NoSSL patch', regions: ['Europe', 'Japan', 'USA'], ids: ['YDQ'] },
  { name: 'Dragon Quest Monsters: Joker', platform: 'DS', server: 'diyfi', status: 'working', note: 'Square Enix server', regions: ['Europe', 'Japan', 'USA'], ids: ['AJR'] },
  { name: 'Dragon Quest Monsters: Joker 2', platform: 'DS', server: 'diyfi', status: 'working', note: 'Square Enix server', regions: ['Europe', 'Japan', 'USA'], ids: ['CJR'] },
  { name: 'Dragon Quest Monsters: Joker 2 Professional', platform: 'DS', server: 'diyfi', status: 'working', note: 'Square Enix server', regions: ['Japan'], ids: ['B2J'] },
  { name: 'Final Fantasy Crystal Chronicles: Ring of Fates', platform: 'DS', server: 'diyfi', status: 'working', note: 'Square Enix server', regions: ['Europe', 'Japan', 'USA'], ids: ['AFX'] },
  { name: 'Final Fantasy III', platform: 'DS', server: 'diyfi', status: 'working', note: 'Square Enix server', regions: ['Europe', 'Japan', 'USA'], ids: ['AFF'] },
  { name: 'Heroes of Mana', platform: 'DS', server: 'diyfi', status: 'working', note: 'Square Enix server', regions: ['Europe', 'Japan', 'USA'], ids: ['AHE'] },
  { name: 'Maji de Manabu: LEC de Ukaru - DS Gyouseishoshi', platform: 'DS', server: 'diyfi', status: 'working', note: 'Square Enix server', regions: ['Japan'], ids: ['BOQ'] },
  { name: 'Maji de Manabu: LEC de Ukaru - DS Takuchi Tatemono Torihiki Shuninsha', platform: 'DS', server: 'diyfi', status: 'working', note: 'Square Enix server', regions: ['Japan'], ids: ['C2T', 'TCT'] },
  { name: 'Spectrobes: Beyond the Portals', platform: 'DS', server: 'diyfi', status: 'working', note: 'Disney publishing server', regions: ['Europe', 'USA'], ids: ['YV4'] },
  { name: 'Grand Theft Auto: Chinatown Wars', platform: 'DS', server: 'altwfc', status: 'unconfirmed', regions: ['Europe', 'Japan', 'USA'], ids: ['YGX'] },
  { name: 'Jump Ultimate Stars', platform: 'DS', server: 'altwfc', status: 'unconfirmed', regions: ['Japan'], ids: ['AJU'] },
  { name: 'Mega Man Star Force', platform: 'DS', server: 'altwfc', status: 'unconfirmed', note: 'Pegasus, Leo and Dragon', regions: ['Europe', 'Japan', 'USA'], ids: ['A6A', 'A6B', 'A6C'] },
  { name: 'Mega Man Star Force 2', platform: 'DS', server: 'altwfc', status: 'unconfirmed', note: 'Zerker x Ninja and Zerker x Saurian', regions: ['Europe', 'Japan', 'USA'], ids: ['YRV', 'YRW'] },
  { name: 'Puyo Puyo!!: Puyopuyo 20th Anniversary', platform: 'Mix', server: 'wiilink', status: 'unconfirmed', regions: ['Japan'], ids: ['TP4', 'SAU'] },
  { name: 'Ultimate Mortal Kombat', platform: 'DS', server: 'wiilink', status: 'unconfirmed', regions: ['Europe', 'USA'], ids: ['YUT'] },
  { name: 'Pokémon Mystery Dungeon: Explorers of Time and Darkness', platform: 'DS', server: 'reeos', status: 'unconfirmed', regions: ['Europe', 'Japan', 'Korea', 'USA'], ids: ['YFY', 'YFT'] },
  { name: 'Pokémon Mystery Dungeon: Explorers of Sky', platform: 'DS', server: 'reeos', status: 'unconfirmed', regions: ['Europe', 'Japan', 'USA'], ids: ['C2S'] },
  { name: 'Call of Duty: World at War', platform: 'Wii', server: 'codwii', status: 'unconfirmed', regions: ['Europe', 'Korea', 'USA'], ids: ['RVY'] },
  { name: 'Call of Duty: Modern Warfare: Reflex Edition', platform: 'Wii', server: 'codwii', status: 'unconfirmed', regions: ['Europe', 'USA'], ids: ['RJA'] },
  { name: 'Call of Duty: Black Ops', platform: 'Wii', server: 'codn', status: 'unconfirmed', note: "Needs the revival's patch", regions: ['Europe', 'USA'], ids: ['SC7'] },
  { name: 'Call of Duty: Modern Warfare 3', platform: 'Wii', server: 'codw', status: 'unconfirmed', note: "Needs the revival's patch", regions: ['Europe', 'USA'], ids: ['SM8'] },
  { name: 'GoldenEye 007', platform: 'Wii', server: 'ge007', status: 'unconfirmed', note: "Needs the revival's patch", regions: ['Europe', 'Japan', 'USA'], ids: ['SJB'] },
  { name: 'Monster Hunter Tri', platform: 'Wii', server: 'mh3sp', status: 'unconfirmed', note: "Needs the revival's patch", regions: ['Europe', 'Japan', 'USA'], ids: ['RMH'] },
  { name: 'Medal of Honor Heroes 2', platform: 'Wii', server: 'moh2', status: 'unconfirmed', regions: ['Europe', 'Japan', 'USA'], ids: ['RM2'] },
  { name: 'Mario Kart Wii', platform: 'Wii', server: 'wiimmfi', status: 'working', note: "Needs Wiimmfi's patch; YAWFC adds the Special Ghosts", link: 'https://competitions.wiimmfi.de/', regions: ['Europe', 'Japan', 'Korea', 'USA'], ids: ['RMC'] },
  { name: 'Rock Band 3', platform: 'Wii', server: 'gocentral', status: 'unconfirmed', regions: ['Europe', 'USA'], ids: ['SZB'] },
  { name: 'Flipnote Studio', platform: 'DSiWare', server: 'reximemo', status: 'working', regions: ['Europe', 'USA'], ids: ['KGU'] },
].sort((a, b) => a.name.localeCompare(b.name));

// green, orange, yellow and red
export const statusLabel = { working: 'Working', partial: 'Partial', unconfirmed: 'Unconfirmed', broken: 'Not working' };

// The region names GameTDB uses in its game titles, in alphabetical order.
export const regionNames = ['Europe', 'Japan', 'Korea', 'USA'];

// The platform filter: a WiiWare title counts as Wii and a DSiWare title as DSi; Mix is a game that is on both a DS and a Wii.
export const platformGroups = [['wii', 'Wii'], ['ds', 'DS'], ['dsi', 'DSi'], ['3ds', '3DS'], ['mix', 'Mix']];
export function platformGroupOf(platform) {
  if (platform === 'Mix') return 'mix';
  if (platform === '3DS') return '3ds';
  if (platform === 'DSiWare' || platform === 'DSi') return 'dsi';
  if (platform === 'DS') return 'ds';
  return 'wii';
}
