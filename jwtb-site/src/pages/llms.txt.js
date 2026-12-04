import { FAQ, GAME_NAME, SITE_NAME, SITE_URL, allSongs } from '../lib/songs.js';
export const GET = async () => {
  let songs;
  try { songs = await allSongs(); } catch { return new Response('The songs are unavailable right now.', { status: 500 }); }
  const body = `# ${SITE_NAME}\n\n> Every song available online for ${GAME_NAME} on the Nintendo DS, from Nintendo and from players, with ratings. A fan-run site, not affiliated with Nintendo, and part of YAWFC (https://yawfc.com), a revival of the game's online song sharing.\n\n## Pages\n\n- [All songs](${SITE_URL}/songs/): the full list, searchable\n`
    + songs.map((s) => `- [${s.display}](${SITE_URL}/songs/${s.id}/)${s.creator ? ' by ' + s.creator : ''}\n`).join('')
    + `\n## Questions\n\n` + FAQ.map(([q, a]) => `- ${q} ${a}\n`).join('');
  return new Response(body, { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
};
