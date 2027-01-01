// The games YAWFC hosts itself (server: 'yawfc' in games.js), the pages that describe them (/games/<slug>/) and the three with a
// site of their own. A game that does not work yet is not listed.
import { games } from './games.js';

export const hostedGames = games.filter((g) => g.server === 'yawfc' && g.status !== 'broken');

// the two with their own sites; a match is the name or the name followed by a colon (the Mario vs. Donkey Kong games)
export const ownSites = { 'Mario vs. Donkey Kong': 'https://mvdk.yawfc.com/', 'Jam with the Band': 'https://jwtb.yawfc.com/', 'Wii Music': 'https://wiimusic.quatricsoftware.com/' };
export const hostedSite = (name) => Object.entries(ownSites).find(([k]) => name === k || name.startsWith(`${k}:`))?.[1];

const kebab = (s) => s.toLowerCase().normalize('NFKD').replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
const nameCount = {};
for (const g of hostedGames) nameCount[g.name] = (nameCount[g.name] ?? 0) + 1;
// a game that is on two platforms (Guinness World Records) gets the platform in its slug
export const slugOf = (g) => (nameCount[g.name] > 1 ? `${kebab(g.name)}-${kebab(g.platform)}` : kebab(g.name));
export const pageOf = (g) => `/games/${slugOf(g)}/`;

// the first page of a game's name, for lists that show names only
export const pageByName = {};
for (const g of hostedGames) pageByName[g.name] ??= pageOf(g);

export const platformLabel = {
  Wii: 'Wii',
  WiiWare: 'Wii (WiiWare)',
  DS: 'Nintendo DS',
  DSiWare: 'Nintendo DSi (DSiWare)',
  '3DS': 'Nintendo 3DS',
};
// which connection steps apply: a Wii and a DS (or DSi) differ, and a 3DS has its own
export const consoleOf = (g) => (g.platform === 'Wii' || g.platform === 'WiiWare' ? 'wii' : g.platform === '3DS' ? '3ds' : 'ds');
