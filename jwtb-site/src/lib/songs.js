// Songs come from wwfc's JSON API (GET /api/songs), cached for 30 seconds like the Go site did.
export const SITE_URL = 'https://jwtb.yawfc.com';
export const SITE_NAME = 'Jam with the Band Songs';
export const GAME_NAME = 'Jam with the Band';
export const API_URL = (process.env.API_URL || 'http://127.0.0.1:80').replace(/\/$/, '');

export const FAQ = [
  ['Which songs are on this site?', 'Every song the revived online service for Jam with the Band offers: the songs Nintendo made available for the game, and the songs players have uploaded since.'],
  ["Is this Nintendo's site?", 'No. This is a fan-run site. The songs come from YAWFC (yawfc.com), a fan-run replacement for Nintendo Wi-Fi Connection, which Nintendo shut down on 20 May 2014. YAWFC revives this game\'s online song sharing.'],
  ['Which version of the game works?', 'The European version of Jam with the Band for the Nintendo DS (also called Daigasso! Band Brothers DX in Japan) is supported. The American and Japanese versions are not served yet.'],
  ['How do I get a song into my game?', "Connect your game to YAWFC, then open the game's online song list and download it from there. The game lists the same songs as this site."],
  ['Can I upload my own song?', 'Yes. Songs you upload from the game appear here after the game sends them, with the name and creator you gave them.'],
];

const MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
export const fmtDate = (d, long = false) => {
  const m = MONTHS[d.getUTCMonth()];
  return `${d.getUTCDate()} ${long ? m : m.slice(0, 3)} ${d.getUTCFullYear()}`;
};

function toSong(s) {
  const created = new Date(s.created);
  const display = (s.name || '').trim() || `Song ${s.id}`;
  return {
    id: s.id, display, creator: (s.creator || '').trim(), official: !!s.official,
    ratings: s.ratings, average: s.average, created,
    stamp: Math.floor(created.getTime() / 1000), date: fmtDate(created), dateLong: fmtDate(created, true),
    stars: s.ratings > 0 ? `${s.average.toFixed(1)} / 5 from ${s.ratings} rating${s.ratings === 1 ? '' : 's'}` : '',
  };
}

let cache = null, cachedAt = 0;
export const dropCache = () => { cache = null; };

export async function allSongs() {
  if (cache && Date.now() - cachedAt < 30000) return cache;
  const rows = [];
  for (let offset = 0; ; offset += 500) {
    const res = await fetch(`${API_URL}/api/songs?sort=newest&limit=500&offset=${offset}`);
    if (!res.ok) throw new Error(`songs API ${res.status}`);
    const { songs } = await res.json();
    rows.push(...songs);
    if (songs.length < 500) break;
  }
  cache = rows.map(toSong);
  cachedAt = Date.now();
  return cache;
}

export const faqLd = () => FAQ.map(([q, a]) => ({ '@type': 'Question', name: q, acceptedAnswer: { '@type': 'Answer', text: a } }));
