import { SITE_URL, allSongs } from '../lib/songs.js';
export const GET = async () => {
  let songs;
  try { songs = await allSongs(); } catch { return new Response('The songs are unavailable right now.', { status: 500 }); }
  return new Response(`<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n<url><loc>${SITE_URL}/</loc></url>\n<url><loc>${SITE_URL}/songs/</loc></url>\n${songs.map((s) => `<url><loc>${SITE_URL}/songs/${s.id}/</loc></url>\n`).join('')}</urlset>\n`,
    { headers: { 'Content-Type': 'application/xml; charset=utf-8' } });
};
